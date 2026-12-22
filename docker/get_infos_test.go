package docker

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"sub-store-manager-cli/vars"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/go-connections/nat"
)

func TestSelectPublishedPort(t *testing.T) {
	t.Run("prefers IPv4 over IPv6 on dual-stack hosts", func(t *testing.T) {
		ports := []container.Port{
			{IP: "::", PrivatePort: 3000, PublicPort: 3000, Type: "tcp"},
			{IP: "0.0.0.0", PrivatePort: 3000, PublicPort: 3000, Type: "tcp"},
		}
		got, ok := selectPublishedPort(ports)
		if !ok {
			t.Fatal("expected published port, got none")
		}
		if got.HostIP != "0.0.0.0" || got.Public != "3000" || got.Private != "3000" || got.Type != "tcp" {
			t.Fatalf("unexpected port info: %+v", got)
		}
	})

	t.Run("skips unpublished exposed ports", func(t *testing.T) {
		ports := []container.Port{
			{IP: "", PrivatePort: 3000, PublicPort: 0, Type: "tcp"},
			{IP: "127.0.0.1", PrivatePort: 3000, PublicPort: 3001, Type: "tcp"},
		}
		got, ok := selectPublishedPort(ports)
		if !ok {
			t.Fatal("expected published port, got none")
		}
		if got.HostIP != "127.0.0.1" || got.Public != "3001" {
			t.Fatalf("unexpected port info: %+v", got)
		}
	})

	t.Run("falls back to IPv6 when no IPv4 binding exists", func(t *testing.T) {
		ports := []container.Port{
			{IP: "::1", PrivatePort: 3000, PublicPort: 3000, Type: "tcp"},
		}
		got, ok := selectPublishedPort(ports)
		if !ok {
			t.Fatal("expected published port, got none")
		}
		if got.HostIP != "::1" || got.Public != "3000" {
			t.Fatalf("unexpected port info: %+v", got)
		}
	})

	t.Run("returns false when no port is published", func(t *testing.T) {
		if _, ok := selectPublishedPort(nil); ok {
			t.Fatal("expected false for empty ports")
		}
		if _, ok := selectPublishedPort([]container.Port{{PrivatePort: 3000, PublicPort: 0, Type: "tcp"}}); ok {
			t.Fatal("expected false for unpublished port")
		}
	})
}

func TestPortInfoFromBindings(t *testing.T) {
	t.Run("backend prefers 3000/tcp and IPv4", func(t *testing.T) {
		bindings := nat.PortMap{
			"3000/tcp": {
				{HostIP: "::", HostPort: "3001"},
				{HostIP: "127.0.0.1", HostPort: "3001"},
			},
		}
		got, err := portInfoFromBindings(bindings, vars.ContainerTypeBE)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.HostIP != "127.0.0.1" || got.Public != "3001" || got.Private != "3000" || got.Type != "tcp" {
			t.Fatalf("unexpected port info: %+v", got)
		}
	})

	t.Run("empty HostIP defaults to 0.0.0.0", func(t *testing.T) {
		bindings := nat.PortMap{
			"80/tcp": {{HostIP: "", HostPort: "8080"}},
		}
		got, err := portInfoFromBindings(bindings, vars.ContainerTypeFE)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.HostIP != "0.0.0.0" || got.Public != "8080" || got.Private != "80" {
			t.Fatalf("unexpected port info: %+v", got)
		}
	})

	t.Run("empty bindings returns error", func(t *testing.T) {
		if _, err := portInfoFromBindings(nil, vars.ContainerTypeBE); err == nil {
			t.Fatal("expected error for empty bindings")
		}
	})
}

func TestResolveContainerNetwork(t *testing.T) {
	cases := []struct {
		name    string
		summary container.Summary
		want    string
	}{
		{
			name: "default bridge mode",
			summary: container.Summary{
				HostConfig: struct {
					NetworkMode string            `json:",omitempty"`
					Annotations map[string]string `json:",omitempty"`
				}{NetworkMode: "bridge"},
			},
			want: "",
		},
		{
			name: "default mode",
			summary: container.Summary{
				HostConfig: struct {
					NetworkMode string            `json:",omitempty"`
					Annotations map[string]string `json:",omitempty"`
				}{NetworkMode: "default"},
			},
			want: "",
		},
		{
			name: "custom network in HostConfig",
			summary: container.Summary{
				HostConfig: struct {
					NetworkMode string            `json:",omitempty"`
					Annotations map[string]string `json:",omitempty"`
				}{NetworkMode: "substore-net"},
			},
			want: "substore-net",
		},
		{
			name: "custom network via NetworkSettings fallback",
			summary: container.Summary{
				NetworkSettings: &container.NetworkSettingsSummary{
					Networks: map[string]*network.EndpointSettings{
						"bridge":  {},
						"my-mesh": {},
					},
				},
			},
			want: "my-mesh",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveContainerNetwork(tc.summary); got != tc.want {
				t.Fatalf("resolveContainerNetwork() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDeleteImageReturnsErrorWithoutForce(t *testing.T) {
	var sawForce string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/_ping":
			w.Header().Set("Api-Version", "1.47")
			_, _ = w.Write([]byte("OK"))
		case r.Method == http.MethodDelete && strings.Contains(r.URL.Path, "/images/"):
			sawForce = r.URL.Query().Get("force")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"message":"image is being used by running container"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	t.Setenv("DOCKER_HOST", "tcp://"+strings.TrimPrefix(srv.URL, "http://"))
	t.Setenv("DOCKER_API_VERSION", "")
	t.Setenv("DOCKER_TLS_VERIFY", "")
	t.Setenv("DOCKER_CERT_PATH", "")

	oldInit, oldDC, oldCtx := dcIsInit, dc, dcCtx
	dcIsInit = false
	InitDockerClient()
	defer func() {
		dcIsInit, dc, dcCtx = oldInit, oldDC, oldCtx
	}()

	c := Container{
		ImageName:       vars.DockerNameBE,
		DockerContainer: container.Summary{ImageID: "sha256:deadbeef"},
	}
	err := c.DeleteImage()
	if err == nil {
		t.Fatal("expected error when image is in use, got nil")
	}
	if sawForce == "1" || sawForce == "true" {
		t.Fatalf("DeleteImage should not force-remove images in use, got force=%q", sawForce)
	}
}
