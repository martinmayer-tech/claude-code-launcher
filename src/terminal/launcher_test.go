package terminal

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// hostile holds values that would run code if a shell read them unquoted.
var hostile = []string{
	"a b",
	"it's",
	`say "hi"`,
	"$(touch PWNED)",
	"`touch PWNED`",
	"; touch PWNED",
	"*",
	"-n",
	"",
}

func TestReq002HostileValuesStayOneArgument(t *testing.T) {
	base := t.TempDir()
	work, err := os.MkdirTemp(base, "it's a $(x) `y` ")
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(base, "args.out")
	stub := filepath.Join(base, "stub.sh")
	body := "#!/bin/sh\nfor a in \"$@\"; do printf '%s\\0' \"$a\"; done > \"$OUT\"\n"
	if err := os.WriteFile(stub, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	f := &Fake{Dir: filepath.Join(base, "launchers")}
	w, err := f.Open(t.Context(), OpenRequest{Name: "api", Dir: work, Command: stub, Args: hostile})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(w.Launcher)
	cmd.Env = append(os.Environ(), "OUT="+out)
	if o, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("launcher: %v: %s", err, o)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	got := bytes.Split(bytes.TrimSuffix(data, []byte{0}), []byte{0})
	if len(got) != len(hostile) {
		t.Fatalf("stub got %d arguments, want %d: %q", len(got), len(hostile), got)
	}
	for i, want := range hostile {
		if string(got[i]) != want {
			t.Fatalf("argument %d is %q, want %q", i, got[i], want)
		}
	}
	for _, d := range []string{work, base} {
		if _, err := os.Stat(filepath.Join(d, "PWNED")); err == nil {
			t.Fatalf("a hostile value ran code and created %s", d)
		}
	}
}

func TestReq002FileModes(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "new", "launchers")
	f := &Fake{Dir: dir}
	w, err := f.Open(t.Context(), OpenRequest{Name: "api", Dir: base, Command: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]os.FileMode{dir: 0o700, w.Launcher: 0o700} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Fatalf("%s has mode %o, want %o", path, got, want)
		}
	}
}

func TestReq002RejectsSharedFolder(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	f := &Fake{Dir: dir}
	_, err := f.Open(t.Context(), OpenRequest{Name: "api", Dir: dir, Command: "claude"})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("err %v, want ErrInvalid", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("wrote files: %v", entries)
	}
}

func TestReq002RejectsFileAsFolder(t *testing.T) {
	file := filepath.Join(t.TempDir(), "plain")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	f := &Fake{Dir: file}
	if _, err := f.Open(t.Context(), OpenRequest{Name: "api", Dir: "/tmp", Command: "claude"}); err == nil {
		t.Fatal("want an error for a file in place of a folder")
	}
	if _, err := (&Fake{Dir: filepath.Join(file, "sub")}).Open(t.Context(), OpenRequest{Name: "api", Dir: "/tmp", Command: "claude"}); err == nil {
		t.Fatal("want an error when the folder cannot be created")
	}
}

func TestReq002ShellQuote(t *testing.T) {
	cases := map[string]string{
		"plain":  `'plain'`,
		"it's":   `'it'\''s'`,
		"":       `''`,
		"$(x) `": "'$(x) `'",
	}
	for in, want := range cases {
		if got := shellQuote(in); got != want {
			t.Fatalf("shellQuote(%q) = %s, want %s", in, got, want)
		}
	}
}
