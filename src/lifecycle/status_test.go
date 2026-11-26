package lifecycle

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixedNow() time.Time { return time.Date(2026, 11, 24, 3, 0, 0, 0, time.UTC) }

func TestReq001StatusRoundTripsWithPrivateModes(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ccl")
	st := Status{ID: "0123456789abcdef", Kind: KindUpdate, State: StatusRunning, StartedAt: fixedNow()}
	if err := writeStatus(dir, fixedNow, &st); err != nil {
		t.Fatal(err)
	}
	st.State, st.Outcome, st.VersionBefore, st.VersionAfter = StatusDone, OutcomeUpgraded, "1.0.0", "1.1.0"
	if err := writeStatus(dir, fixedNow, &st); err != nil {
		t.Fatal(err)
	}
	got, ok, err := ReadStatus(dir)
	if err != nil || !ok {
		t.Fatalf("ReadStatus = %+v, %v, %v", got, ok, err)
	}
	if got.Outcome != OutcomeUpgraded || got.VersionBefore != "1.0.0" || got.VersionAfter != "1.1.0" || got.SchemaVersion != 1 || got.State != StatusDone {
		t.Fatalf("status = %+v", got)
	}
	di, _ := os.Stat(dir)
	fi, _ := os.Stat(filepath.Join(dir, updateFile))
	if di.Mode().Perm() != 0o700 || fi.Mode().Perm() != 0o600 {
		t.Fatalf("modes dir %v file %v, want 0700 and 0600", di.Mode().Perm(), fi.Mode().Perm())
	}
}

func TestReq001ReadStatusMissingAndBroken(t *testing.T) {
	dir := t.TempDir()
	if _, ok, err := ReadStatus(dir); ok || err != nil {
		t.Fatalf("missing file: ok %v err %v", ok, err)
	}
	if err := os.WriteFile(filepath.Join(dir, updateFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ReadStatus(dir); err == nil {
		t.Fatal("want an error for invalid JSON")
	}
	if err := os.WriteFile(filepath.Join(dir, updateFile), []byte(`{"schemaVersion":9}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ReadStatus(dir); err == nil {
		t.Fatal("want an error for another schema version")
	}
}

func TestReq001ScrubDropsUrlLinesAndCapsLength(t *testing.T) {
	in := "building\nsee https://claude.ai/code/session_x now\nHTTP proxy line\ndone"
	got := scrub(in)
	if strings.Contains(strings.ToLower(got), "http") || !strings.Contains(got, "building") || !strings.Contains(got, "done") {
		t.Fatalf("scrub = %q", got)
	}
	long := strings.Repeat("a", 10000)
	if n := len(scrub(long)); n > maxDetail {
		t.Fatalf("scrub length %d, want at most %d", n, maxDetail)
	}
}

func TestReq001VersionKeepsFirstLineUpTo64(t *testing.T) {
	if got := cleanVersion("2.1.5 (Claude Code)\nextra"); got != "2.1.5 (Claude Code)" {
		t.Fatalf("cleanVersion = %q", got)
	}
	if got := cleanVersion(strings.Repeat("9", 100)); len(got) != 64 {
		t.Fatalf("length %d, want 64", len(got))
	}
	if got := cleanVersion("see https://x.test"); got != "" {
		t.Fatalf("a URL leaked: %q", got)
	}
}

func TestReq001StatusPathMatchesTheWrittenFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ccl")
	st := Status{ID: "0123456789abcdef", Kind: KindUpdate, State: StatusRunning, StartedAt: fixedNow()}
	if err := writeStatus(dir, fixedNow, &st); err != nil {
		t.Fatal(err)
	}
	path := StatusPath(dir)
	if path != filepath.Join(dir, "update.json") {
		t.Fatalf("StatusPath = %q", path)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the status file is not at StatusPath: %v", err)
	}
}
