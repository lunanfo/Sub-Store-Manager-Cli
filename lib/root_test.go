package lib

import (
	"archive/tar"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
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

func TestValidatePortAndCheckPortOnHost(t *testing.T) {
	for _, valid := range []string{"1", "80", "3000", "65535"} {
		if !ValidatePort(valid) {
			t.Errorf("ValidatePort(%q) = false, want true", valid)
		}
	}
	for _, invalid := range []string{"", "0", "-1", "65536", "080", " 80", "abc"} {
		if ValidatePort(invalid) {
			t.Errorf("ValidatePort(%q) = true, want false", invalid)
		}
	}
	if CheckPort("0") {
		t.Fatal("CheckPort(\"0\") should be false")
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to open listener: %v", err)
	}
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	if CheckPortOnHost("127.0.0.1", port) {
		_ = ln.Close()
		t.Fatalf("expected occupied 127.0.0.1:%s to be unavailable", port)
	}
	_ = ln.Close()
}

func TestValidateEnvEntry(t *testing.T) {
	for _, valid := range []string{"FOO=bar", "FOO=", "FOO=a=b=c"} {
		if err := ValidateEnvEntry(valid); err != nil {
			t.Errorf("ValidateEnvEntry(%q) unexpected error: %v", valid, err)
		}
	}
	for _, invalid := range []string{"", "NO_EQUALS", "=val", " FOO=bar", "FOO =bar", "A B=val"} {
		if err := ValidateEnvEntry(invalid); err == nil {
			t.Errorf("ValidateEnvEntry(%q) expected error, got nil", invalid)
		}
	}
}

func TestCreateTarArchivePreservesRelativePaths(t *testing.T) {
	srcDir := t.TempDir()
	nestedDir := filepath.Join(srcDir, "sub", "dir")
	if err := os.MkdirAll(nestedDir, 0755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "Dockerfile"), []byte("FROM scratch\n"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nestedDir, "app.conf"), []byte("ok\n"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	tarPath := filepath.Join(t.TempDir(), "out.tar")
	if err := CreateTarArchive(srcDir, tarPath); err != nil {
		t.Fatalf("CreateTarArchive failed: %v", err)
	}

	f, err := os.Open(tarPath)
	if err != nil {
		t.Fatalf("open tar failed: %v", err)
	}
	defer f.Close()

	got := map[string]bool{}
	tr := tar.NewReader(f)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("read tar failed: %v", err)
		}
		got[hdr.Name] = true
	}

	for _, want := range []string{"Dockerfile", "sub/dir/app.conf"} {
		if !got[want] {
			t.Errorf("tar missing entry %q; got %v", want, got)
		}
	}
}
