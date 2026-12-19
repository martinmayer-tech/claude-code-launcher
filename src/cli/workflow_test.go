package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReq001ScheduledGovulncheckWorkflow(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "govulncheck.yml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	for _, want := range []string{
		"schedule:",
		"cron:",
		"workflow_dispatch:",
		"pull_request:",
		"contents: read",
		"govulncheck ./...",
		"go-version-file: go.mod",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("workflow lacks %q", want)
		}
	}
	if strings.Contains(text, "write") {
		t.Error("workflow asks for a write permission")
	}
}
