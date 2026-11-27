package projects

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeClaudeJSON(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), ".claude.json")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReq001ParentTrustDoesNotCount(t *testing.T) {
	cfg := writeClaudeJSON(t, `{"projects":{"/work":{"hasTrustDialogAccepted":true}}}`)
	err := CheckTrusted(cfg, "/work/app")
	if !errors.Is(err, ErrNotTrusted) {
		t.Fatalf("got %v, want ErrNotTrusted", err)
	}
	if !strings.Contains(err.Error(), "/work/app") {
		t.Fatalf("error %q does not name the folder", err)
	}
}

func TestReq001FalseFlagFails(t *testing.T) {
	cfg := writeClaudeJSON(t, `{"projects":{"/work/app":{"hasTrustDialogAccepted":false}}}`)
	if err := CheckTrusted(cfg, "/work/app"); !errors.Is(err, ErrNotTrusted) {
		t.Fatalf("got %v", err)
	}
}

func TestReq001MissingFlagFailsAndNamesKey(t *testing.T) {
	cfg := writeClaudeJSON(t, `{"projects":{"/work/app":{}}}`)
	err := CheckTrusted(cfg, "/work/app")
	if !errors.Is(err, ErrNotTrusted) || !strings.Contains(err.Error(), "hasTrustDialogAccepted") {
		t.Fatalf("got %v", err)
	}
}

func TestReq001MissingProjectsKeyFailsClosed(t *testing.T) {
	cfg := writeClaudeJSON(t, `{"other":1}`)
	err := CheckTrusted(cfg, "/work/app")
	if !errors.Is(err, ErrNotTrusted) {
		t.Fatalf("got %v", err)
	}
	if !strings.Contains(err.Error(), cfg) || !strings.Contains(err.Error(), `"projects"`) {
		t.Fatalf("error %q must name the file and the key", err)
	}
}

func TestReq001MissingFileFailsClosed(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "absent.json")
	err := CheckTrusted(cfg, "/work/app")
	if !errors.Is(err, ErrNotTrusted) || !strings.Contains(err.Error(), cfg) {
		t.Fatalf("got %v", err)
	}
}

func TestReq001BadJSONFailsClosed(t *testing.T) {
	cfg := writeClaudeJSON(t, `{not json`)
	err := CheckTrusted(cfg, "/work/app")
	if !errors.Is(err, ErrNotTrusted) || !strings.Contains(err.Error(), cfg) {
		t.Fatalf("got %v", err)
	}
}

func TestReq001UnreadableFileFailsClosed(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "dir")
	if err := os.Mkdir(cfg, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := CheckTrusted(cfg, "/work/app"); !errors.Is(err, ErrNotTrusted) {
		t.Fatalf("got %v", err)
	}
}

func TestReq001TrustedEntryPasses(t *testing.T) {
	cfg := writeClaudeJSON(t, `{"projects":{"/work/app":{"hasTrustDialogAccepted":true,"other":[1]}}}`)
	if err := CheckTrusted(cfg, "/work/app"); err != nil {
		t.Fatal(err)
	}
}

func TestReq001SymlinkResolvedPathPasses(t *testing.T) {
	real := t.TempDir()
	real, err := filepath.EvalSymlinks(real)
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	cfg := writeClaudeJSON(t, `{"projects":{"`+real+`":{"hasTrustDialogAccepted":true}}}`)
	if err := CheckTrusted(cfg, link); err != nil {
		t.Fatal(err)
	}
}

func TestReq001ClaudeJSONPath(t *testing.T) {
	if got := ClaudeJSONPath("/home/x"); got != "/home/x/.claude.json" {
		t.Fatal(got)
	}
}
