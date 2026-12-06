package cli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// standInMain is a ccl that only copies itself on install and prints its
// version. It keeps the script test away from launchd and codesign.
const standInMain = `package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"MODULE/src/cli"
)

func main() {
	if os.Args[1] == "--version" {
		fmt.Println("ccl " + cli.Version)
		return
	}
	fmt.Println("ran " + strings.Join(os.Args[1:], " "))
	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}
	body, err := os.ReadFile(exe)
	if err != nil {
		panic(err)
	}
	bin := filepath.Join(os.Getenv("HOME"), ".local", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "ccl"), body, 0o755); err != nil {
		panic(err)
	}
}
`

func modulePath(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	first, _, _ := strings.Cut(string(body), "\n")
	return strings.TrimSpace(strings.TrimPrefix(first, "module "))
}

type scriptRepo struct {
	dir, home string
	env       []string
}

// newScriptRepo builds a git repo that holds the real install script and a
// stand-in ccl under the real module path.
func newScriptRepo(t *testing.T) *scriptRepo {
	t.Helper()
	needTool(t, "git")
	script, err := os.ReadFile(filepath.Join("..", "..", "scripts", "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	goEnv, err := exec.Command("go", "env", "GOCACHE", "GOPATH").Output()
	if err != nil {
		t.Fatal(err)
	}
	paths := strings.Split(strings.TrimSpace(string(goEnv)), "\n")
	r := &scriptRepo{dir: t.TempDir(), home: t.TempDir()}
	r.env = append(os.Environ(),
		"HOME="+r.home, "GOCACHE="+paths[0], "GOPATH="+paths[1],
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com",
	)
	module := modulePath(t)
	files := map[string]string{
		"go.mod":                  "module " + module + "\n\ngo 1.27\n",
		"scripts/install.sh":      string(script),
		"src/cli/cli.go":          "package cli\n\nvar Version = \"dev\"\n",
		"src/cli/cmd/ccl/main.go": strings.Replace(standInMain, "MODULE", module, 1),
	}
	for name, body := range files {
		path := filepath.Join(r.dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r.git(t, "init", "-q")
	r.git(t, "add", ".")
	r.git(t, "commit", "-qm", "one")
	return r
}

func (r *scriptRepo) git(t *testing.T, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = r.dir, r.env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// install runs the script from a folder outside the repo.
func (r *scriptRepo) install(t *testing.T, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("bash", append([]string{filepath.Join(r.dir, "scripts", "install.sh")}, args...)...)
	cmd.Dir, cmd.Env = t.TempDir(), r.env
	out, err := cmd.CombinedOutput()
	if err == nil {
		return string(out), 0
	}
	var ee *exec.ExitError
	if !errors.As(err, &ee) {
		t.Fatal(err)
	}
	return string(out), ee.ExitCode()
}

func (r *scriptRepo) binary() string { return filepath.Join(r.home, ".local", "bin", "ccl") }

func TestReq001InstallScriptStampsTheNewestTag(t *testing.T) {
	r := newScriptRepo(t)
	r.git(t, "tag", "v1.0.0")
	r.git(t, "commit", "-q", "--allow-empty", "-m", "two")
	r.git(t, "tag", "v9.9.9")
	out, code := r.install(t, "--no-probe")
	if code != 0 || !strings.Contains(out, "ran install --no-probe") {
		t.Fatalf("code %d, output %q", code, out)
	}
	got, err := exec.Command(r.binary(), "--version").Output()
	if err != nil || strings.TrimSpace(string(got)) != "ccl 9.9.9" {
		t.Fatalf("version %q, err %v", got, err)
	}
}

func TestReq001InstallScriptRefusesABadRepo(t *testing.T) {
	for name, c := range map[string]struct{ tag, want string }{
		"no tag":        {"", "git fetch --tags"},
		"not a version": {"nightly", "nightly"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newScriptRepo(t)
			if c.tag != "" {
				r.git(t, "tag", c.tag)
			}
			out, code := r.install(t)
			if code != 1 || !strings.Contains(out, c.want) {
				t.Fatalf("code %d, output %q", code, out)
			}
			if _, err := os.Stat(r.binary()); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("binary: %v", err)
			}
		})
	}
}
