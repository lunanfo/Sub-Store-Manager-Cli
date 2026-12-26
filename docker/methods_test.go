package docker

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseDockerBuildOutputSuccess(t *testing.T) {
	input := `{"stream":"Step 1/2 : FROM nginx:alpine\n"}` + "\n" + `{"stream":"Successfully built abc123\n"}` + "\n"
	var out bytes.Buffer
	if err := parseDockerBuildOutput(strings.NewReader(input), &out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out.String(), "Successfully built abc123") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestParseDockerBuildOutputError(t *testing.T) {
	input := `{"stream":"Step 1/2 : RUN false\n"}` + "\n" + `{"error":"The command '/bin/sh -c false' returned a non-zero code: 1"}` + "\n"
	var out bytes.Buffer
	err := parseDockerBuildOutput(strings.NewReader(input), &out)
	if err == nil {
		t.Fatal("expected build error, got nil")
	}
	if !strings.Contains(err.Error(), "non-zero code: 1") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFrontendDockerfileHasNoDebianBullseye(t *testing.T) {
	if strings.Contains(DockerfileStr.FE, "bullseye") || strings.Contains(DockerfileStr.FE, "apt-get") {
		t.Fatalf("frontend Dockerfile should not depend on EOL debian bullseye or apt-get:\n%s", DockerfileStr.FE)
	}
	if !strings.Contains(DockerfileStr.FE, "COPY nginx.conf /etc/nginx/conf.d/default.conf") {
		t.Fatalf("frontend Dockerfile should copy embedded nginx.conf directly:\n%s", DockerfileStr.FE)
	}
	if !strings.Contains(FrontendNginxConf, "root /app/www;") || !strings.Contains(FrontendNginxConf, "try_files $uri $uri/ /index.html;") {
		t.Fatalf("embedded FrontendNginxConf is missing expected SPA directives:\n%s", FrontendNginxConf)
	}
}

func TestBackendDockerfileUsesExecForm(t *testing.T) {
	if !strings.Contains(DockerfileStr.NodeWithDataEnv, "ENV SUB_STORE_DATA_BASE_PATH=/app/config") ||
		!strings.Contains(DockerfileStr.NodeWithDataEnv, `CMD ["node", "sub-store.bundle.js"]`) {
		t.Fatalf("NodeWithDataEnv Dockerfile should use ENV + exec form CMD:\n%s", DockerfileStr.NodeWithDataEnv)
	}
	if !strings.Contains(DockerfileStr.Node, "exec node ../sub-store.bundle.js") {
		t.Fatalf("Node Dockerfile should exec node to receive SIGTERM:\n%s", DockerfileStr.Node)
	}
}
