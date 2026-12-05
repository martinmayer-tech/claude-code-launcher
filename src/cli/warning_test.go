package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

// setVersion stamps the version for one test.
func setVersion(t *testing.T, v string) {
	t.Helper()
	saved := Version
	Version = v
	t.Cleanup(func() { Version = saved })
}

func TestReq002InstallWarnsOnADevBinary(t *testing.T) {
	swapInstall(t)
	setVersion(t, "dev")
	out, errOut, code := run("install", "--no-probe")
	if code != 0 {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	for _, want := range []string{"Installed ccl at ", "warn ", "scripts/install.sh"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestReq002InstallWarnsInJSON(t *testing.T) {
	swapInstall(t)
	setVersion(t, "dev")
	out, _, code := run("install", "--no-probe", "--json")
	var got struct{ Warning string }
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 {
		t.Fatalf("code %d, out %q, err %v", code, out, err)
	}
	if !strings.Contains(got.Warning, "scripts/install.sh") {
		t.Fatalf("warning %q", got.Warning)
	}
}

func TestReq002InstallDoesNotWarnOnAStampedBinary(t *testing.T) {
	swapInstall(t)
	setVersion(t, "9.9.9")
	for _, args := range [][]string{{"install", "--no-probe"}, {"install", "--no-probe", "--json"}} {
		out, _, code := run(args...)
		if code != 0 || strings.Contains(out, "warn") || strings.Contains(out, "scripts/install.sh") {
			t.Fatalf("%v: code %d, out %q", args, code, out)
		}
	}
}
