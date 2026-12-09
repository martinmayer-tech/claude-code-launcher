package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// useNotifyRunner swaps the process runner for one that records its call.
func useNotifyRunner(t *testing.T, err error) *[][]string {
	t.Helper()
	var calls [][]string
	saved := notifyRun
	notifyRun = func(bin string, args []string) error {
		calls = append(calls, append([]string{bin}, args...))
		return err
	}
	t.Cleanup(func() { notifyRun = saved })
	return &calls
}

func TestReq002NotifyPassesTheTextThroughArgv(t *testing.T) {
	calls := useNotifyRunner(t, nil)
	if err := (tuiBackend{}).Notify("ccl", `Session a"; do shell script "x" waits`); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 1 {
		t.Fatalf("calls = %v", *calls)
	}
	call := (*calls)[0]
	if call[0] != "/usr/bin/osascript" {
		t.Errorf("binary = %q", call[0])
	}
	n := len(call)
	if call[n-3] != "--" || call[n-2] != "ccl" || call[n-1] != `Session a"; do shell script "x" waits` {
		t.Errorf("tail = %q", call[n-3:])
	}
	script := strings.Join(call[1:n-3], "\n")
	if !strings.Contains(script, "on run argv") || strings.Contains(script, "Session") || strings.Contains(script, "shell script") {
		t.Errorf("script holds caller text or lacks argv: %q", script)
	}
}

func TestReq002NotifyReturnsTheRunError(t *testing.T) {
	useNotifyRunner(t, errors.New("boom"))
	err := (tuiBackend{}).Notify("ccl", "Session a waits for you")
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err = %v", err)
	}
}

func TestReq002NotifyEnabledReadsTheSetting(t *testing.T) {
	data := motionData(t)
	if !(tuiBackend{}).NotifyEnabled() {
		t.Fatal("no file must mean on")
	}
	if err := os.WriteFile(filepath.Join(data, "notify"), []byte("off\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if (tuiBackend{}).NotifyEnabled() {
		t.Fatal("the setting off must return false")
	}
}

func TestReq002NotifyEnabledIsOnWhenTheStoreFails(t *testing.T) {
	saved := projectDataDir
	projectDataDir = func() (string, error) { return "", errors.New("no home") }
	t.Cleanup(func() { projectDataDir = saved })
	if !(tuiBackend{}).NotifyEnabled() {
		t.Fatal("an unreadable store must leave notify on")
	}
}
