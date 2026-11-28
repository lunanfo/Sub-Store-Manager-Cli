package lib

import (
	"strings"
	"testing"
)

func TestGenerateBackendPath(t *testing.T) {
	p1 := GenerateBackendPath()
	p2 := GenerateBackendPath()
	if !strings.HasPrefix(p1, "/") || len(p1) != 21 {
		t.Fatalf("unexpected generated path %q (len=%d)", p1, len(p1))
	}
	if p1 == p2 {
		t.Fatalf("expected distinct random paths, got %q twice", p1)
	}
}

func TestNormalizeBackendPath(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"/", "/"},
		{"///", "/"},
		{"secret", "/secret"},
		{"/secret/", "/secret"},
		{"  /my/path/  ", "/my/path"},
	}
	for _, c := range cases {
		if got := NormalizeBackendPath(c.in); got != c.want {
			t.Errorf("NormalizeBackendPath(%q) = %q, want %q", c.in, got, c.want)
		}
	}

	for _, autoIn := range []string{"", "auto", "AUTO"} {
		got := NormalizeBackendPath(autoIn)
		if !strings.HasPrefix(got, "/") || len(got) != 21 {
			t.Errorf("NormalizeBackendPath(%q) = %q, expected random path", autoIn, got)
		}
	}
}

func TestMergeAndExtractEnv(t *testing.T) {
	base := []string{
		"SUB_STORE_CORS_ALLOWED_ORIGINS=https://a.example.com",
		"TZ=Asia/Shanghai",
	}
	merged := MergeEnv(base, []string{
		"SUB_STORE_CORS_ALLOWED_ORIGINS=https://a.example.com,https://b.example.com",
		"TZ=",
		"FOO=bar=baz",
	})
	want := []string{
		"FOO=bar=baz",
		"SUB_STORE_CORS_ALLOWED_ORIGINS=https://a.example.com,https://b.example.com",
	}
	if !EnvEqual(merged, want) {
		t.Fatalf("MergeEnv = %v, want %v", merged, want)
	}

	val, found, rest := ExtractEnvKey([]string{"A=1", "KEY=v1", "KEY=v2"}, "KEY")
	if !found || val != "v2" || !EnvEqual(rest, []string{"A=1"}) {
		t.Fatalf("ExtractEnvKey = (%q, %v, %v)", val, found, rest)
	}
}
