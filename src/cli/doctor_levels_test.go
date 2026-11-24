package cli

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type levelCheck struct {
	Name   string
	Ok     bool
	Status string
	Detail string
	Fix    string
}

func doctorJSON(t *testing.T) ([]levelCheck, int) {
	t.Helper()
	out, _, code := run("doctor", "--json")
	var got struct{ Checks []levelCheck }
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("stdout %q: %v", out, err)
	}
	return got.Checks, code
}

func TestReq003LevelsInJSON(t *testing.T) {
	withChecks(t,
		Check{Name: "a-ok", Run: pass("fine")},
		Check{Name: "b-warn", Run: func() (string, error) { return "", Warn("sleeps", "run caffeinate -s") }},
		Check{Name: "c-fail", Run: func() (string, error) { return "", Fail("broken", "reinstall") }},
		Check{Name: "d-plain", Run: func() (string, error) { return "", errors.New("plain") }})
	got, code := doctorJSON(t)
	if code != 1 || len(got) != 4 {
		t.Fatalf("code %d, checks %+v", code, got)
	}
	want := []levelCheck{
		{"a-ok", true, "ok", "fine", ""},
		{"b-warn", true, "warn", "sleeps", "run caffeinate -s"},
		{"c-fail", false, "fail", "broken", "reinstall"},
		{"d-plain", false, "fail", "plain", ""},
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("check %d = %+v, want %+v", i, got[i], w)
		}
	}
}

func TestReq003WarningOnlyExitsZero(t *testing.T) {
	withChecks(t, Check{Name: "w", Run: func() (string, error) { return "", Warn("minor", "do this") }})
	if _, code := doctorJSON(t); code != 0 {
		t.Fatalf("code %d, want 0", code)
	}
}

func TestReq003TextShowsLevelAndFix(t *testing.T) {
	withChecks(t,
		Check{Name: "w", Run: func() (string, error) { return "", Warn("minor", "do this") }},
		Check{Name: "x", Run: func() (string, error) { return "", Fail("major", "do that") }})
	out, _, code := run("doctor")
	if code != 1 {
		t.Fatalf("code %d", code)
	}
	for _, want := range []string{"warn w: minor", "fix: do this", "FAIL x: major", "fix: do that"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q lacks %q", out, want)
		}
	}
}

func TestReq003CheckErrorMessage(t *testing.T) {
	var err error = Warn("m", "f")
	var ce *CheckError
	if !errors.As(err, &ce) || ce.Error() != "m" || ce.Level != LevelWarn || ce.Fix != "f" {
		t.Fatalf("got %+v", ce)
	}
}
