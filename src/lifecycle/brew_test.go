package lifecycle

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestReq002FindCaskPrefersLatest(t *testing.T) {
	cases := []struct {
		list, want string
	}{
		{"git\nclaude-code\nclaude-code@latest\n", "claude-code@latest"},
		{"git\nclaude-code\n", "claude-code"},
		{"claude-code-extra\nother\n", ""},
		{"", ""},
	}
	for _, c := range cases {
		if got := pickCask(c.list); got != c.want {
			t.Errorf("pickCask(%q) = %q, want %q", c.list, got, c.want)
		}
	}
}

func TestReq002FindBrewUsesTheFirstExistingPath(t *testing.T) {
	got := findBrew(func(p string) bool { return p == "/usr/local/bin/brew" })
	if got != "/usr/local/bin/brew" {
		t.Fatalf("findBrew = %q", got)
	}
	if got := findBrew(func(string) bool { return false }); got != "" {
		t.Fatalf("findBrew = %q, want empty", got)
	}
}

func TestReq002ExecRunnerCapturesOutputAndExitCode(t *testing.T) {
	r := ExecRunner{}
	out, err := r.Run(context.Background(), Cmd{Path: "/bin/sh", Args: []string{"-c", "echo hi; echo $CCL_T"}, Env: []string{"CCL_T=yes"}})
	if err != nil || !strings.Contains(out, "hi") || !strings.Contains(out, "yes") {
		t.Fatalf("out %q err %v", out, err)
	}
	_, err = r.Run(context.Background(), Cmd{Path: "/bin/sh", Args: []string{"-c", "exit 3"}})
	if err == nil {
		t.Fatal("want an error for a non-zero exit")
	}
	if _, err = r.Run(context.Background(), Cmd{Path: "/no/such/binary"}); err == nil {
		t.Fatal("want an error for a missing binary")
	}
}

func TestReq002TimeoutStopsTheWholeProcessGroup(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	out, err := ExecRunner{}.Run(ctx, Cmd{Path: "/bin/sh", Args: []string{"-c", "sleep 30 & echo $!; wait"}})
	if err == nil {
		t.Fatal("want an error after the timeout")
	}
	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Fatalf("ctx err = %v", ctx.Err())
	}
	if time.Since(start) > 5*time.Second {
		t.Fatalf("the runner took %v", time.Since(start))
	}
	pid, perr := strconv.Atoi(strings.TrimSpace(out))
	if perr != nil {
		t.Fatalf("grandchild pid not in output %q", out)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if kerr := syscall.Kill(pid, 0); errors.Is(kerr, syscall.ESRCH) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("grandchild %d still runs", pid)
}

func TestReq002FileExists(t *testing.T) {
	if !fileExists(os.Args[0]) || fileExists("/no/such/file") {
		t.Fatal("fileExists gave a wrong answer")
	}
}

func TestReq004ExecRunnerRunsInDir(t *testing.T) {
	dir := t.TempDir()
	out, err := ExecRunner{}.Run(context.Background(), Cmd{Path: "/bin/pwd", Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	got := strings.TrimPrefix(strings.TrimSpace(out), "/private")
	if got != strings.TrimPrefix(dir, "/private") {
		t.Fatalf("pwd = %q, want %q", got, dir)
	}
}
