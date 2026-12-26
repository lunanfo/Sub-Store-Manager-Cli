package docker

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-resty/resty/v2"

	"sub-store-manager-cli/lib"
	"sub-store-manager-cli/vars"
)

// TestCheckVersionValidQueriesTagDirectly 保证版本校验走 /releases/tags/{tag} 精确查询。
// 旧实现遍历 release 列表，只覆盖第一页（30 条），回退到较老版本会被误判为非法。
func TestCheckVersionValidQueriesTagDirectly(t *testing.T) {
	var gotPath string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/repos/sub-store-org/Sub-Store/releases/tags/2.44.23" ||
			r.URL.Path == "/repos/sub-store-org/Sub-Store-Front-End/releases/tags/2.34.3" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"tag_name":"ok"}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"Not Found"}`))
	}))
	defer srv.Close()

	oldBase, oldHC := githubAPIBase, lib.HC
	githubAPIBase = srv.URL
	lib.HC = resty.New()
	defer func() {
		githubAPIBase, lib.HC = oldBase, oldHC
	}()

	backend := Container{ContainerType: vars.ContainerTypeBE, Version: "2.44.23"}
	if !backend.CheckVersionValid() {
		t.Fatalf("backend version 2.44.23 should be valid, request path: %s", gotPath)
	}
	if want := "/repos/sub-store-org/Sub-Store/releases/tags/2.44.23"; gotPath != want {
		t.Fatalf("backend request path = %s, want %s", gotPath, want)
	}

	backend.Version = "1.0.0"
	if backend.CheckVersionValid() {
		t.Fatal("backend version 1.0.0 should be invalid")
	}

	frontend := Container{ContainerType: vars.ContainerTypeFE, Version: "2.34.3"}
	if !frontend.CheckVersionValid() {
		t.Fatalf("frontend version 2.34.3 should be valid, request path: %s", gotPath)
	}
	if want := "/repos/sub-store-org/Sub-Store-Front-End/releases/tags/2.34.3"; gotPath != want {
		t.Fatalf("frontend request path = %s, want %s", gotPath, want)
	}
}

func TestFetchLatestVersionAndRateLimitErrors(t *testing.T) {
	status := http.StatusOK
	body := `{"tag_name":"2.45.0"}`
	var gotPath string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	oldBase, oldHC := githubAPIBase, lib.HC
	githubAPIBase = srv.URL
	lib.HC = resty.New()
	defer func() {
		githubAPIBase, lib.HC = oldBase, oldHC
	}()

	be := Container{ContainerType: vars.ContainerTypeBE}
	got, err := be.fetchLatestVersion()
	if err != nil {
		t.Fatalf("fetchLatestVersion unexpected error: %v", err)
	}
	if got != "2.45.0" || gotPath != "/repos/sub-store-org/Sub-Store/releases/latest" {
		t.Fatalf("fetchLatestVersion = (%q, path=%q)", got, gotPath)
	}

	// Simulate GitHub API 403 rate limit
	status = http.StatusForbidden
	body = `{"message":"API rate limit exceeded"}`
	if _, err := be.fetchLatestVersion(); err == nil {
		t.Fatal("expected error on 403 rate limit from fetchLatestVersion")
	}

	be.Version = "2.45.0"
	if valid, err := be.checkVersionValid(); err == nil || valid {
		t.Fatalf("expected error on 403 rate limit from checkVersionValid, got valid=%v err=%v", valid, err)
	}
}

// TestSplitImageRef 覆盖带 registry 端口的镜像引用，旧实现按 ":" 切分会漏掉这类容器。
func TestSplitImageRef(t *testing.T) {
	cases := []struct {
		ref   string
		name  string
		tag   string
		valid bool
	}{
		{"ssm-backend:2.14.50", "ssm-backend", "2.14.50", true},
		{"ssm-backend/abc123:2.14.50", "ssm-backend/abc123", "2.14.50", true},
		{"registry.local:5000/ssm-backend:2.14.50", "registry.local:5000/ssm-backend", "2.14.50", true},
		{"ssm-backend", "", "", false},
		{"ssm-backend:", "", "", false},
	}

	for _, c := range cases {
		name, tag, ok := splitImageRef(c.ref)
		if ok != c.valid || name != c.name || tag != c.tag {
			t.Fatalf("splitImageRef(%q) = (%q, %q, %v), want (%q, %q, %v)",
				c.ref, name, tag, ok, c.name, c.tag, c.valid)
		}
	}

	if got := shortImageName("registry.local:5000/ssm-backend"); got != "ssm-backend" {
		t.Fatalf("shortImageName = %q, want ssm-backend", got)
	}
}
