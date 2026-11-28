package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReq007LicenceFileNamesEveryLinkedModule(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go tool on the path")
	}
	root := filepath.Join("..", "..")
	cmd := exec.Command("go", "list", "-deps", "-f", "{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}{{end}}{{end}}", "./src/cli/cmd/ccl")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOOS=darwin")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	body, err := os.ReadFile(filepath.Join(root, "THIRD_PARTY_LICENSES.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	seen := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) != 2 || seen[line] {
			continue
		}
		seen[line] = true
		row := "| `" + f[0] + "` | " + f[1] + " | "
		i := strings.Index(text, row)
		if i < 0 {
			t.Errorf("THIRD_PARTY_LICENSES.md lacks %s %s", f[0], f[1])
			continue
		}
		rest := text[i+len(row):]
		licence, _, _ := strings.Cut(rest, " |")
		if strings.TrimSpace(licence) == "" {
			t.Errorf("%s has no licence name", f[0])
		}
	}
	if len(seen) == 0 {
		t.Fatal("go list reported no module")
	}
}
