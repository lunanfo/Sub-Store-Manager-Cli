package cmd

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"sub-store-manager-cli/docker"
	"sub-store-manager-cli/vars"

	"github.com/docker/docker/api/types/container"
	"github.com/spf13/cobra"
)

func TestResolveUpdateNetwork(t *testing.T) {
	cases := []struct {
		name        string
		oldNetwork  string
		networkFlag string
		changed     bool
		want        string
	}{
		{"preserves custom network when omitted", "substore-net", "", false, "substore-net"},
		{"preserves default bridge when omitted", "", "", false, ""},
		{"overrides with custom network", "", "my-net", true, "my-net"},
		{"switches custom network", "old-net", "new-net", true, "new-net"},
		{"resets to default bridge with bridge", "old-net", "bridge", true, ""},
		{"resets to default bridge with default", "old-net", "default", true, ""},
		{"resets to default bridge with empty string", "old-net", "", true, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveUpdateNetwork(tc.oldNetwork, tc.networkFlag, tc.changed); got != tc.want {
				t.Fatalf("resolveUpdateNetwork(%q, %q, %v) = %q, want %q",
					tc.oldNetwork, tc.networkFlag, tc.changed, got, tc.want)
			}
		})
	}
}

func TestUpdateNetworkFlagRegistered(t *testing.T) {
	flag := updateCmd.Flags().Lookup("network")
	if flag == nil {
		t.Fatal("--network flag is not registered on the update command")
	}
}

func TestDockerClientInitOnlyOnDockerSubcommands(t *testing.T) {
	if versionCmd.PreRun != nil {
		t.Fatal("versionCmd should not require Docker client initialization")
	}

	for _, c := range []*cobra.Command{lsCmd, newCmd, stopCmd, startCmd, deleteCmd, updateCmd} {
		if c.PreRun == nil {
			t.Errorf("%s command should initialize Docker client in PreRun", c.Use)
		}
	}
}

func TestReplaceContainerRollbackOnStartFailure(t *testing.T) {
	var (
		mu     sync.Mutex
		events []string
	)
	record := func(e string) {
		mu.Lock()
		events = append(events, e)
		mu.Unlock()
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/_ping":
			w.Header().Set("Api-Version", "1.47")
			_, _ = w.Write([]byte("OK"))
		case strings.HasSuffix(r.URL.Path, "/containers/old-id/stop"):
			record("stop:old-id")
			w.WriteHeader(http.StatusNoContent)
		case strings.HasSuffix(r.URL.Path, "/containers/old-id/rename"):
			name := r.URL.Query().Get("name")
			if strings.HasPrefix(name, "ssm-backend-ssm-backup-") {
				record("rename:backup")
			} else {
				record("rename:" + name)
			}
			w.WriteHeader(http.StatusNoContent)
		case strings.HasSuffix(r.URL.Path, "/containers/create"):
			record("create:new")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"message":"simulated create failure"}`))
		case strings.HasSuffix(r.URL.Path, "/containers/old-id/start"):
			record("start:old-id")
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && strings.Contains(r.URL.Path, "/containers/old-id"):
			record("delete:old-id")
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected Docker request: %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	t.Setenv("DOCKER_HOST", "tcp://"+strings.TrimPrefix(srv.URL, "http://"))
	t.Setenv("DOCKER_API_VERSION", "")
	t.Setenv("DOCKER_TLS_VERIFY", "")
	t.Setenv("DOCKER_CERT_PATH", "")

	oldConfigDir := vars.ConfigDir
	vars.ConfigDir = t.TempDir()
	defer func() { vars.ConfigDir = oldConfigDir }()

	docker.ResetDockerClientForTest()
	docker.InitDockerClient()
	defer docker.ResetDockerClientForTest()

	oldC := &docker.Container{
		Name:          "ssm-backend",
		ImageName:     vars.DockerNameBE,
		Version:       "2.44.0",
		ContainerType: vars.ContainerTypeBE,
		DockerContainer: container.Summary{
			ID:    "old-id",
			State: "running",
		},
	}
	newC := &docker.Container{
		Name:          "ssm-backend",
		ImageName:     vars.DockerNameBE,
		Version:       "2.45.0",
		ContainerType: vars.ContainerTypeBE,
		HostPort:      "3000",
		Private:       true,
	}

	err := replaceContainer(oldC, newC, true)
	if err == nil {
		t.Fatal("expected error from replaceContainer on create failure")
	}

	want := []string{"stop:old-id", "rename:backup", "create:new", "rename:ssm-backend", "start:old-id"}
	mu.Lock()
	defer mu.Unlock()
	if len(events) != len(want) {
		t.Fatalf("rollback events = %v, want %v", events, want)
	}
	for i := range want {
		if events[i] != want[i] {
			t.Fatalf("event[%d] = %q, want %q (all=%v)", i, events[i], want[i], events)
		}
	}
}
