package terminal

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// call is one recorded runner call.
type call struct {
	name string
	args []string
}

// stubRunner records each call and answers from a function.
type stubRunner struct {
	calls  []call
	answer func(ctx context.Context, c call) ([]byte, []byte, error)
	// deadline is the context deadline of the last call.
	deadline time.Time
}

func (r *stubRunner) Run(ctx context.Context, name string, args ...string) ([]byte, []byte, error) {
	c := call{name, append([]string(nil), args...)}
	r.calls = append(r.calls, c)
	if d, ok := ctx.Deadline(); ok {
		r.deadline = d
	}
	if r.answer == nil {
		return []byte("42\t/dev/ttys003\n"), nil, nil
	}
	return r.answer(ctx, c)
}

func newAdapter(t *testing.T, r Runner) (*AppleScript, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "launchers")
	return &AppleScript{Dir: dir, Runner: r, NewID: func() string { return "uuid-1" }}, dir
}

func openReq(t *testing.T, name string) OpenRequest {
	t.Helper()
	return OpenRequest{Name: name, Dir: t.TempDir(), Command: "claude", Args: []string{"--remote-control"}}
}

func TestReq003FixedArgv(t *testing.T) {
	r := &stubRunner{}
	a, dir := newAdapter(t, r)
	name := `it's "a b" $(touch PWNED) ` + "`x`"
	w, err := a.Open(t.Context(), openReq(t, name))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.calls) != 1 {
		t.Fatalf("%d calls, want 1", len(r.calls))
	}
	c := r.calls[0]
	want := []string{filepath.Join(dir, "open.applescript"), w.Launcher, "ccl:" + name + ":uuid-1"}
	if c.name != "/usr/bin/osascript" {
		t.Fatalf("ran %q", c.name)
	}
	if strings.Join(c.args, "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("args %q, want %q", c.args, want)
	}
}

func TestReq003ScriptSourceHoldsNoUserText(t *testing.T) {
	r := &stubRunner{}
	a, dir := newAdapter(t, r)
	name := `it's "a b" $(touch PWNED)`
	if _, err := a.Open(t.Context(), openReq(t, name)); err != nil {
		t.Fatal(err)
	}
	// A stale or tampered file must be replaced by the embedded source.
	if err := os.WriteFile(filepath.Join(dir, "close.applescript"), []byte("tampered"), 0o600); err != nil {
		t.Fatal(err)
	}
	w := Window{ID: "42", Launcher: filepath.Join(dir, "launcher-uuid-1.sh")}
	if err := a.Close(t.Context(), w); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{"open.applescript": openScript, "close.applescript": closeScript} {
		got, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Fatalf("%s differs from the embedded source", file)
		}
		if strings.Contains(string(got), "PWNED") {
			t.Fatalf("%s holds user text", file)
		}
		info, _ := os.Stat(filepath.Join(dir, file))
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("%s has mode %o", file, info.Mode().Perm())
		}
	}
}

func TestReq003ParsesResult(t *testing.T) {
	a, _ := newAdapter(t, &stubRunner{})
	w, err := a.Open(t.Context(), openReq(t, "api"))
	if err != nil {
		t.Fatal(err)
	}
	if w.ID != "42" || w.TTY != "/dev/ttys003" || w.Title != "ccl:api:uuid-1" {
		t.Fatalf("window %+v", w)
	}
	if _, err := os.Stat(w.Launcher); err != nil {
		t.Fatalf("launcher missing: %v", err)
	}
}

func TestReq003RejectsBadOutput(t *testing.T) {
	for _, out := range []string{"", "garbage", "42\n", "\t/dev/ttys1", "x1\t/dev/ttys1"} {
		r := &stubRunner{answer: func(context.Context, call) ([]byte, []byte, error) {
			return []byte(out), nil, nil
		}}
		a, dir := newAdapter(t, r)
		if _, err := a.Open(t.Context(), openReq(t, "api")); err == nil {
			t.Fatalf("output %q: want an error", out)
		}
		if _, err := os.Stat(filepath.Join(dir, "launcher-uuid-1.sh")); err != nil {
			t.Fatalf("output %q: launcher removed after a parse failure: %v", out, err)
		}
	}
}

func TestReq003OpenValidatesFirst(t *testing.T) {
	r := &stubRunner{}
	a, dir := newAdapter(t, r)
	_, err := a.Open(t.Context(), OpenRequest{Name: "a\nb", Dir: "/tmp", Command: "claude"})
	if !errors.Is(err, ErrInvalid) || len(r.calls) != 0 {
		t.Fatalf("err %v, %d calls", err, len(r.calls))
	}
	if _, statErr := os.Stat(dir); statErr == nil {
		t.Fatal("created the launcher folder for an invalid request")
	}
}

func TestReq003CloseArgv(t *testing.T) {
	r := &stubRunner{}
	a, dir := newAdapter(t, r)
	if err := a.Close(t.Context(), Window{ID: "42"}); err != nil {
		t.Fatal(err)
	}
	c := r.calls[0]
	if c.name != "/usr/bin/osascript" || len(c.args) != 2 ||
		c.args[0] != filepath.Join(dir, "close.applescript") || c.args[1] != "42" {
		t.Fatalf("call %+v", c)
	}
	for _, id := range []string{"", "4 2", "-1", "x", "1; do"} {
		if err := a.Close(t.Context(), Window{ID: id}); !errors.Is(err, ErrInvalid) {
			t.Fatalf("id %q: err %v, want ErrInvalid", id, err)
		}
	}
}

func TestReq003ExecRunner(t *testing.T) {
	var r ExecRunner
	out, _, err := r.Run(t.Context(), "/bin/echo", "hi there")
	if err != nil || string(out) != "hi there\n" {
		t.Fatalf("out %q, err %v", out, err)
	}
	_, stderr, err := r.Run(t.Context(), "/bin/sh", "-c", "echo oops >&2; exit 3")
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 3 || string(stderr) != "oops\n" {
		t.Fatalf("stderr %q, err %v", stderr, err)
	}
}

func failWith(stderr string) func(context.Context, call) ([]byte, []byte, error) {
	return func(context.Context, call) ([]byte, []byte, error) {
		return nil, []byte(stderr), errors.New("exit status 1")
	}
}

func TestReq004Timeout(t *testing.T) {
	r := &stubRunner{answer: func(ctx context.Context, _ call) ([]byte, []byte, error) {
		<-ctx.Done()
		return nil, nil, ctx.Err()
	}}
	a, dir := newAdapter(t, r)
	a.Timeout = 20 * time.Millisecond
	start := time.Now()
	_, err := a.Open(t.Context(), openReq(t, "api"))
	if !errors.Is(err, ErrTimeout) || time.Since(start) > time.Second {
		t.Fatalf("err %v after %v", err, time.Since(start))
	}
	if _, statErr := os.Stat(filepath.Join(dir, "launcher-uuid-1.sh")); statErr != nil {
		t.Fatalf("launcher removed after a timeout: %v", statErr)
	}
	if err := a.Close(t.Context(), Window{ID: "1"}); !errors.Is(err, ErrTimeout) {
		t.Fatalf("close err %v, want ErrTimeout", err)
	}
}

func TestReq004DefaultTimeout(t *testing.T) {
	r := &stubRunner{}
	a, _ := newAdapter(t, r)
	if _, err := a.Open(t.Context(), openReq(t, "api")); err != nil {
		t.Fatal(err)
	}
	if left := time.Until(r.deadline); left < 10*time.Second || left > 15*time.Second {
		t.Fatalf("deadline in %v, want about 15s", left)
	}
}

func TestReq004CallerCancel(t *testing.T) {
	r := &stubRunner{answer: func(ctx context.Context, _ call) ([]byte, []byte, error) {
		<-ctx.Done()
		return nil, nil, ctx.Err()
	}}
	a, _ := newAdapter(t, r)
	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(10*time.Millisecond, cancel)
	_, err := a.Open(ctx, openReq(t, "api"))
	if !errors.Is(err, context.Canceled) || errors.Is(err, ErrTimeout) {
		t.Fatalf("err %v, want context.Canceled", err)
	}
}

func TestReq004Permission(t *testing.T) {
	a, dir := newAdapter(t, &stubRunner{answer: failWith("execution error: Not authorized to send Apple events to Terminal. (-1743)")})
	_, err := a.Open(t.Context(), openReq(t, "api"))
	if !errors.Is(err, ErrPermission) || !strings.Contains(err.Error(), "Automation") {
		t.Fatalf("err %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "launcher-uuid-1.sh")); statErr == nil {
		t.Fatal("launcher left behind after a failure")
	}
	if err := a.Close(t.Context(), Window{ID: "1"}); !errors.Is(err, ErrPermission) {
		t.Fatalf("close err %v, want ErrPermission", err)
	}
}

func TestReq004WindowNotFound(t *testing.T) {
	a, _ := newAdapter(t, &stubRunner{answer: failWith("execution error: Can't get window. (-1728)")})
	if err := a.Close(t.Context(), Window{ID: "7"}); !errors.Is(err, ErrWindowNotFound) {
		t.Fatalf("err %v, want ErrWindowNotFound", err)
	}
}

func TestReq004OtherFailure(t *testing.T) {
	a, _ := newAdapter(t, &stubRunner{answer: failWith("syntax error (-2741)")})
	_, err := a.Open(t.Context(), openReq(t, "api"))
	if err == nil || errors.Is(err, ErrPermission) || !strings.Contains(err.Error(), "syntax error (-2741)") ||
		!strings.Contains(err.Error(), "exit status 1") {
		t.Fatalf("err %v", err)
	}
	if err := a.Close(t.Context(), Window{ID: "1"}); err == nil || errors.Is(err, ErrWindowNotFound) {
		t.Fatalf("close err %v", err)
	}
}

func TestReq004CloseRemovesLauncher(t *testing.T) {
	a, _ := newAdapter(t, &stubRunner{})
	w, err := a.Open(t.Context(), openReq(t, "api"))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Close(t.Context(), w); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(w.Launcher); err == nil {
		t.Fatal("launcher left behind after close")
	}
	if err := a.Close(t.Context(), w); err != nil {
		t.Fatalf("close with a missing launcher: %v", err)
	}
}

func TestReq004DefaultsAndUnreachableDir(t *testing.T) {
	a := &AppleScript{Dir: filepath.Join(t.TempDir(), "x")}
	if a.runner() == nil || a.timeout() != 15*time.Second {
		t.Fatal("defaults not applied")
	}
	file := filepath.Join(t.TempDir(), "plain")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	b := &AppleScript{Dir: file, Runner: &stubRunner{}}
	if err := b.Close(t.Context(), Window{ID: "1"}); err == nil {
		t.Fatal("want an error when the folder is a file")
	}
}

func TestStep32Req001RejectsTheWordTab(t *testing.T) {
	r := &stubRunner{answer: func(context.Context, call) ([]byte, []byte, error) {
		return []byte("999tab/dev/ttys001\n"), nil, nil
	}}
	a, _ := newAdapter(t, r)
	_, err := a.Open(t.Context(), openReq(t, "api"))
	if err == nil || !strings.Contains(err.Error(), "unexpected osascript output") {
		t.Fatalf("err %v, want unexpected osascript output", err)
	}
}

func TestStep32Req001ScriptsJoinWithCharacterID9(t *testing.T) {
	for name, src := range map[string]string{"open": openScript, "list": listScript} {
		if !strings.Contains(src, "character id 9") {
			t.Fatalf("%s.applescript does not join with character id 9", name)
		}
		if strings.Contains(src, "& tab &") {
			t.Fatalf("%s.applescript joins with the word tab", name)
		}
	}
}

func TestStep32Req002ListReadsInBulk(t *testing.T) {
	if strings.Contains(listScript, "repeat with w in windows") {
		t.Fatal("list.applescript reads each window in its own Apple event")
	}
	if !strings.Contains(listScript, "of every window") {
		t.Fatal("list.applescript does not read ids, ttys, and titles in bulk")
	}
}

func TestStep32Req003OsascriptErrorRemovesTheLauncher(t *testing.T) {
	a, dir := newAdapter(t, &stubRunner{answer: failWith("boom")})
	if _, err := a.Open(t.Context(), openReq(t, "api")); err == nil {
		t.Fatal("want an error")
	}
	if _, err := os.Stat(filepath.Join(dir, "launcher-uuid-1.sh")); err == nil {
		t.Fatal("launcher left behind when no window opened")
	}
}

func TestStep32Req006InvalidIndexMeansWindowNotFound(t *testing.T) {
	a, _ := newAdapter(t, &stubRunner{answer: failWith("execution error: Terminal got an error: Can't get id. Invalid index. (-1719)")})
	if err := a.Close(t.Context(), Window{ID: "7"}); !errors.Is(err, ErrWindowNotFound) {
		t.Fatalf("err %v, want ErrWindowNotFound", err)
	}
}

func TestStep32Req006CloseEndsTheProgramsOnTheTTY(t *testing.T) {
	if !strings.Contains(closeScript, "kill -HUP") {
		t.Fatal("close.applescript leaves a running program to block the close")
	}
}

func TestStep32Req006CloseChecksTheWindowIsGone(t *testing.T) {
	if !strings.Contains(closeScript, "the window stayed open") {
		t.Fatal("close.applescript reports success for a window that stayed open")
	}
}
