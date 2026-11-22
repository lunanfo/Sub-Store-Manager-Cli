package docker

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/versions"
)

// TestClientNegotiatesModernAPIVersion guards against the Docker client being
// pinned to an API version that current Docker Engine releases reject
// ("client version 1.43 is too old. Minimum supported API version is 1.44").
// The fake daemon advertises API 1.52 and records the version the client uses
// when listing containers.
func TestClientNegotiatesModernAPIVersion(t *testing.T) {
	var (
		mu      sync.Mutex
		sawPath string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/_ping":
			w.Header().Set("Api-Version", "1.52")
			w.Header().Set("Ostype", "linux")
			w.Header().Set("Docker-Experimental", "false")
			_, _ = w.Write([]byte("OK"))
		case strings.HasSuffix(r.URL.Path, "/containers/json"):
			mu.Lock()
			sawPath = r.URL.Path
			mu.Unlock()

			// Reject old API versions the same way Docker Engine >= 25 does.
			version := strings.Split(strings.TrimPrefix(r.URL.Path, "/v"), "/")[0]
			if versions.LessThan(version, "1.44") {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"message":"client version ` + version +
					` is too old. Minimum supported API version is 1.44, please upgrade your client to a newer version"}`))
				return
			}

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte("[]"))
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	t.Setenv("DOCKER_HOST", "tcp://"+strings.TrimPrefix(srv.URL, "http://"))
	t.Setenv("DOCKER_API_VERSION", "")
	t.Setenv("DOCKER_TLS_VERIFY", "")
	t.Setenv("DOCKER_CERT_PATH", "")

	dcIsInit = false
	InitDockerClient()

	if _, err := dc.ContainerList(dcCtx, container.ListOptions{All: true}); err != nil {
		t.Fatalf("ContainerList failed: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()

	if sawPath == "" {
		t.Fatal("daemon never received a containers/json request")
	}

	version := strings.Split(strings.TrimPrefix(sawPath, "/v"), "/")[0]
	if versions.LessThan(version, "1.44") {
		t.Fatalf("client used API version %s, but the daemon requires >= 1.44 (path %s)", version, sawPath)
	}
}
