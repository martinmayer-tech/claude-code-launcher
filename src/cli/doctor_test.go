package cli

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// withChecks swaps the check registry for the test and restores it after.
func withChecks(t *testing.T, cs ...Check) {
	t.Helper()
	saved := checks
	checks = map[string]Check{}
	t.Cleanup(func() { checks = saved })
	for _, c := range cs {
		RegisterCheck(c)
	}
}

func pass(detail string) func() (string, error) {
	return func() (string, error) { return detail, nil }
}

func TestReq003AllChecksPass(t *testing.T) {
	withChecks(t, Check{Name: "b-two", Run: pass("two")}, Check{Name: "a-one", Run: pass("one")})
	out, _, code := run("doctor")
	if code != 0 {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "a-one") || !strings.Contains(lines[1], "b-two") {
		t.Fatalf("lines %q", lines)
	}
}

func TestReq003FailingCheckJSON(t *testing.T) {
	withChecks(t,
		Check{Name: "good", Run: pass("fine")},
		Check{Name: "bad", Run: func() (string, error) { return "", errors.New("broken") }})
	out, _, code := run("doctor", "--json")
	var got struct {
		Checks []struct {
			Name   string
			Ok     bool
			Detail string
		}
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("stdout %q: %v", out, err)
	}
	if code != 1 || len(got.Checks) != 2 {
		t.Fatalf("code %d, checks %+v", code, got.Checks)
	}
	if got.Checks[0].Name != "bad" || got.Checks[0].Ok || got.Checks[0].Detail != "broken" {
		t.Fatalf("bad check %+v", got.Checks[0])
	}
	if got.Checks[1].Name != "good" || !got.Checks[1].Ok {
		t.Fatalf("good check %+v", got.Checks[1])
	}
}

func TestReq003FailingCheckText(t *testing.T) {
	withChecks(t, Check{Name: "bad", Run: func() (string, error) { return "", errors.New("broken") }})
	out, errOut, code := run("doctor")
	if code != 1 || !strings.Contains(out, "FAIL") || !strings.Contains(out, "broken") || errOut != "" {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
	}
}

func TestReq003RegisterCheckRejectsBadNames(t *testing.T) {
	withChecks(t, Check{Name: "dup", Run: pass("x")})
	for _, name := range []string{"", "dup"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("RegisterCheck(%q) did not panic", name)
				}
			}()
			RegisterCheck(Check{Name: name})
		}()
	}
}

func TestReq003PlatformCheck(t *testing.T) {
	saved := goos
	t.Cleanup(func() { goos = saved })
	goos = "darwin"
	if detail, err := checkPlatform(); err != nil || detail != "darwin" {
		t.Fatalf("darwin: %q, %v", detail, err)
	}
	goos = "linux"
	if _, err := checkPlatform(); err == nil {
		t.Fatal("linux passed the platform check")
	}
}

func TestReq003PlatformCheckIsRegistered(t *testing.T) {
	if _, ok := checks["platform"]; !ok {
		t.Fatal("platform check is not registered")
	}
}
