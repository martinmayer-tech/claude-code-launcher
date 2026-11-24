package cli

import (
	"errors"
	"strings"
	"testing"
)

func TestReq003RestoreReopensEachSessionOnce(t *testing.T) {
	e := newJobEnv(t, "api", "web")
	if _, _, code := run("snapshot"); code != 0 {
		t.Fatalf("snapshot exit %d", code)
	}
	out, errOut, code := run("restore")
	if code != 0 || !strings.Contains(out, "reopened") || !strings.Contains(out, "done") {
		t.Fatalf("exit %d, output %q, stderr %q", code, out, errOut)
	}
	if e.opener.opens["api"] != 1 || e.opener.opens["web"] != 1 {
		t.Fatalf("opens = %v", e.opener.opens)
	}
	if out, _, code = run("restore"); code != 0 || !strings.Contains(out, "No job") || e.opener.opens["api"] != 1 {
		t.Fatalf("second restore: exit %d, output %q, opens %v", code, out, e.opener.opens)
	}
}

func TestReq003RestoreWithNoJobExits0(t *testing.T) {
	newJobEnv(t)
	out, _, code := run("restore", "--json")
	if code != 0 || !strings.Contains(out, `"idle":true`) {
		t.Fatalf("exit %d, output %q", code, out)
	}
}

func TestReq003RestoreFailureExits1AndRetries(t *testing.T) {
	e := newJobEnv(t, "a", "b")
	e.opener.fail["a"] = errors.New("exited within 10 seconds")
	run("snapshot")
	out, _, code := run("restore")
	if code != 1 || !strings.Contains(out, "reopen-failed") || !strings.Contains(out, "exited within 10 seconds") || e.opener.opens["b"] != 1 {
		t.Fatalf("exit %d, output %q, opens %v", code, out, e.opener.opens)
	}
	delete(e.opener.fail, "a")
	if _, _, code = run("restore"); code != 0 || e.opener.opens["a"] != 1 || e.opener.opens["b"] != 1 {
		t.Fatalf("retry exit %d, opens %v", code, e.opener.opens)
	}
}

func TestReq003RestoreRejectsArguments(t *testing.T) {
	newJobEnv(t)
	if _, _, code := run("restore", "api"); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
}

func TestReq003RestoreOfAnEmptyJobPrintsNoBlankLine(t *testing.T) {
	newJobEnv(t)
	run("snapshot")
	out, _, code := run("restore")
	if code != 0 || out != "The job reads done.\n" {
		t.Fatalf("exit %d, output %q", code, out)
	}
}
