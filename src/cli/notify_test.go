package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReq001NotifyPrintsAndSetsTheState(t *testing.T) {
	data := motionData(t)
	out, _, code := run("notify")
	if code != 0 || !strings.Contains(out, "notify on") {
		t.Fatalf("code %d, out %q", code, out)
	}
	if out, _, code = run("notify", "off"); code != 0 || !strings.Contains(out, "notify off") {
		t.Fatalf("code %d, out %q", code, out)
	}
	if body, err := os.ReadFile(filepath.Join(data, "notify")); err != nil || string(body) != "off\n" {
		t.Fatalf("file %q, %v", body, err)
	}
	if out, _, code = run("notify"); code != 0 || !strings.Contains(out, "notify off") {
		t.Fatalf("code %d, out %q", code, out)
	}
	if out, _, code = run("--json", "notify", "on"); code != 0 || !strings.Contains(out, `"notify":"on"`) {
		t.Fatalf("code %d, out %q", code, out)
	}
}

func TestReq001NotifyRejectsOtherArguments(t *testing.T) {
	data := motionData(t)
	for _, args := range [][]string{{"notify", "maybe"}, {"notify", "on", "off"}} {
		_, errOut, code := run(args...)
		if code != 2 || !strings.Contains(errOut, "usage: ccl notify [on|off]") {
			t.Errorf("%v: code %d, err %q", args, code, errOut)
		}
	}
	if _, err := os.Stat(filepath.Join(data, "notify")); err == nil {
		t.Error("a rejected call must write no file")
	}
}

func TestReq001NotifyHelpPageExists(t *testing.T) {
	out, _, code := run("help", "notify")
	if code != 0 || !strings.Contains(out, "ccl notify [on|off]") {
		t.Fatalf("code %d, out %q", code, out)
	}
}
