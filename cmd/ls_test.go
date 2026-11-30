package cmd

import (
	"strings"
	"testing"
)

func TestLsEnvFlagRegistered(t *testing.T) {
	flag := lsCmd.Flags().Lookup("env")
	if flag == nil {
		t.Fatal("--env flag is not registered on the ls command")
	}
	if flag.Shorthand != "e" {
		t.Fatalf("ls --env shorthand = %q, want %q", flag.Shorthand, "e")
	}
}

func TestFormatEnvBlock(t *testing.T) {
	if got := formatEnvBlock("ssm-frontend", nil); got != "" {
		t.Fatalf("expected empty output for no envs, got %q", got)
	}

	got := formatEnvBlock("ssm-backend", []string{
		"SUB_STORE_BACKEND_PREFIX=true",
		"SUB_STORE_CORS_ALLOWED_ORIGINS=https://a.example.com, https://b.example.com",
		"SUB_STORE_FRONTEND_BACKEND_PATH=/abc123",
	})

	for _, want := range []string{
		"[ssm-backend]",
		"SUB_STORE_BACKEND_PREFIX",
		"= true",
		"SUB_STORE_FRONTEND_BACKEND_PATH = /abc123",
		"    - https://a.example.com",
		"    - https://b.example.com",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("formatEnvBlock output missing %q:\n%s", want, got)
		}
	}
}
