package terminal

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testUUID = "0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d"

func TestReq004ListParsesWindows(t *testing.T) {
	r := &stubRunner{answer: func(context.Context, call) ([]byte, []byte, error) {
		return []byte("11\t/dev/ttys001\tccl:api:" + testUUID + "\n12\t/dev/ttys002\t\nbroken line\n"), nil, nil
	}}
	a, dir := newAdapter(t, r)
	got, err := a.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "11" || got[0].TTY != "/dev/ttys001" || got[0].Title != "ccl:api:"+testUUID {
		t.Fatalf("windows %+v", got)
	}
	if got[1].ID != "12" || got[1].Title != "" {
		t.Fatalf("second window %+v", got[1])
	}
	if len(r.calls) != 1 || r.calls[0].name != "/usr/bin/osascript" || strings.Join(r.calls[0].args, "|") != filepath.Join(dir, "list.applescript") {
		t.Fatalf("calls %+v", r.calls)
	}
	src, err := os.ReadFile(filepath.Join(dir, "list.applescript"))
	if err != nil || string(src) != listScript {
		t.Fatalf("script file %q: %v", src, err)
	}
}

func TestReq004ListMapsPermissionError(t *testing.T) {
	r := &stubRunner{answer: func(context.Context, call) ([]byte, []byte, error) {
		return nil, []byte("execution error: Not authorized (-1743)"), errors.New("exit status 1")
	}}
	a, _ := newAdapter(t, r)
	if _, err := a.List(t.Context()); !errors.Is(err, ErrPermission) {
		t.Fatalf("error %v, want ErrPermission", err)
	}
}

func TestReq004SendPassesTextThroughArgv(t *testing.T) {
	r := &stubRunner{answer: func(context.Context, call) ([]byte, []byte, error) { return nil, nil, nil }}
	a, dir := newAdapter(t, r)
	if err := a.Send(t.Context(), Window{ID: "42"}, "/exit"); err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(dir, "send.applescript"), "42", "/exit"}
	if len(r.calls) != 1 || strings.Join(r.calls[0].args, "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("calls %+v, want args %q", r.calls, want)
	}
	src, err := os.ReadFile(filepath.Join(dir, "send.applescript"))
	if err != nil || string(src) != sendScript || strings.Contains(string(src), "/exit") {
		t.Fatalf("script file holds the text or differs: %v", err)
	}
}

func TestReq004SendRefusesBadInput(t *testing.T) {
	r := &stubRunner{}
	a, _ := newAdapter(t, r)
	cases := map[string]struct {
		w    Window
		text string
	}{
		"empty text":      {Window{ID: "1"}, ""},
		"control char":    {Window{ID: "1"}, "/exit\n"},
		"NUL":             {Window{ID: "1"}, "a\x00b"},
		"too long":        {Window{ID: "1"}, strings.Repeat("x", 256)},
		"non numeric id":  {Window{ID: "1; do"}, "/exit"},
		"negative id":     {Window{ID: "-1"}, "/exit"},
		"leading zero id": {Window{ID: "01"}, "/exit"},
		"empty window id": {Window{}, "/exit"},
	}
	for name, c := range cases {
		if err := a.Send(t.Context(), c.w, c.text); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: error %v, want ErrInvalid", name, err)
		}
	}
	if len(r.calls) != 0 {
		t.Fatalf("osascript ran %d times for bad input", len(r.calls))
	}
}

func TestReq004SendMapsWindowGone(t *testing.T) {
	r := &stubRunner{answer: func(context.Context, call) ([]byte, []byte, error) {
		return nil, []byte("execution error: Can't get window (-1728)"), errors.New("exit status 1")
	}}
	a, _ := newAdapter(t, r)
	if err := a.Send(t.Context(), Window{ID: "9"}, "/exit"); !errors.Is(err, ErrWindowNotFound) {
		t.Fatalf("error %v, want ErrWindowNotFound", err)
	}
}

func TestReq004CloseRemovesLauncherByTitle(t *testing.T) {
	r := &stubRunner{answer: func(context.Context, call) ([]byte, []byte, error) { return nil, nil, nil }}
	a, dir := newAdapter(t, r)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	launcher := launcherPath(dir, testUUID)
	other := launcherPath(dir, "11111111-2222-4333-8444-555555555555")
	for _, p := range []string{launcher, other} {
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.Close(t.Context(), Window{ID: "7", Title: "ccl:api:" + testUUID}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(launcher); !os.IsNotExist(err) {
		t.Fatalf("launcher for the title remains: %v", err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatalf("another launcher was removed: %v", err)
	}
}

func TestReq004CloseIgnoresBadTitle(t *testing.T) {
	r := &stubRunner{answer: func(context.Context, call) ([]byte, []byte, error) { return nil, nil, nil }}
	a, dir := newAdapter(t, r)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(dir, "launcher-..-evil.sh")
	if err := os.WriteFile(keep, []byte("x"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"", "ccl:api:not-a-uuid", "ccl:api:../../etc/passwd", "plain title"} {
		if err := a.Close(t.Context(), Window{ID: "7", Title: title}); err != nil {
			t.Fatalf("title %q: %v", title, err)
		}
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("file removed: %v", err)
	}
}

func TestReq004FakeListAndSend(t *testing.T) {
	f := &Fake{Dir: filepath.Join(t.TempDir(), "launchers")}
	w, err := f.Open(t.Context(), OpenRequest{Name: "api", Dir: t.TempDir(), Command: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := f.List(t.Context())
	if err != nil || len(got) != 1 || got[0].ID != w.ID {
		t.Fatalf("list %+v: %v", got, err)
	}
	var seen string
	f.OnSend = func(_ Window, text string) { seen = text }
	if err := f.Send(t.Context(), w, "/exit"); err != nil {
		t.Fatal(err)
	}
	if lines := f.Sent(); len(lines) != 1 || lines[0].WindowID != w.ID || lines[0].Text != "/exit" || seen != "/exit" {
		t.Fatalf("sent %+v, seen %q", lines, seen)
	}
	if err := f.Send(t.Context(), Window{ID: "99"}, "/exit"); !errors.Is(err, ErrWindowNotFound) {
		t.Fatalf("unknown window: %v", err)
	}
	if err := f.Send(t.Context(), w, "bad\n"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("bad text: %v", err)
	}
}

func TestReq004FakeListFailureAndInterfaces(t *testing.T) {
	f := &Fake{Dir: t.TempDir(), ListErr: ErrPermission}
	if _, err := f.List(t.Context()); !errors.Is(err, ErrPermission) {
		t.Fatalf("error %v", err)
	}
	var _ Terminal = f
	var _ Lister = f
	var _ Sender = f
	var _ Lister = &AppleScript{}
	var _ Sender = &AppleScript{}
}
