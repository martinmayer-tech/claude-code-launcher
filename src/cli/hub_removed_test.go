package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReq002HubCommandIsGone(t *testing.T) {
	_, errOut, code := run("hub", "start")
	if code == 0 || !strings.Contains(errOut, "hub") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	out, _, _ := run("--help")
	if strings.Contains(out, "\n  hub") {
		t.Fatalf("help lists hub:\n%s", out)
	}
}

func TestReq002NoGoFileImportsAHubPackage(t *testing.T) {
	root := filepath.Join("..", "..")
	if _, err := os.Stat(filepath.Join(root, "src", "hub")); !os.IsNotExist(err) {
		t.Fatalf("src/hub remains: %v", err)
	}
	err := filepath.WalkDir(filepath.Join(root, "src"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "hub_removed_test.go") {
			return err
		}
		b, rerr := os.ReadFile(p)
		if rerr == nil && strings.Contains(string(b), "claude-code-launcher/src/hub") {
			t.Errorf("%s imports the hub package", p)
		}
		return rerr
	})
	if err != nil {
		t.Fatal(err)
	}
}
