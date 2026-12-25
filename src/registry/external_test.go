package registry

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// writeSession writes one Claude Code session file named {pid}.json.
func writeSession(t *testing.T, dir string, pid int, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d.json", pid)), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func sessionBody(pid int, id, cwd, status string) string {
	return fmt.Sprintf(`{"pid":%d,"sessionId":%q,"cwd":%q,"status":%q}`, pid, id, cwd, status)
}

// aliveOnly reports every pid in the list as alive.
func aliveOnly(pids ...int) func(int) bool {
	return func(pid int) bool {
		for _, p := range pids {
			if p == pid {
				return true
			}
		}
		return false
	}
}

func externalReg(t *testing.T, dir string, alive func(int) bool) *Registry {
	t.Helper()
	r, _ := newReg(t, WithExternalSource(ClaudeExternals(dir, alive)))
	return r
}

func TestReq001ExternalReturnsLiveFilesInPidOrder(t *testing.T) {
	dir := t.TempDir()
	writeSession(t, dir, 300, sessionBody(300, "s300", "/p/b", "idle"))
	writeSession(t, dir, 100, sessionBody(100, "s100", "/p/a", "waiting"))
	writeSession(t, dir, 200, sessionBody(200, "s200", "/p/c", "busy"))
	got, err := externalReg(t, dir, aliveOnly(100, 300)).External()
	if err != nil {
		t.Fatal(err)
	}
	want := []External{
		{PID: 100, SessionID: "s100", CWD: "/p/a", Status: StatusWaiting},
		{PID: 300, SessionID: "s300", CWD: "/p/b", Status: StatusRunning},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestReq001ExternalDropsASessionThatAnEntryHolds(t *testing.T) {
	dir := t.TempDir()
	writeSession(t, dir, 100, sessionBody(100, "sid-a1", "/p/a", "idle"))
	writeSession(t, dir, 200, sessionBody(200, "other", "/p/a", "idle"))
	r := externalReg(t, dir, aliveOnly(100, 200))
	if err := r.Add(sample("a1")); err != nil {
		t.Fatal(err)
	}
	got, err := r.External()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].SessionID != "other" {
		t.Fatalf("got %+v, want only the session that no entry holds", got)
	}
}

func TestReq001ExternalSkipsBadFiles(t *testing.T) {
	dir := t.TempDir()
	writeSession(t, dir, 1, "not json")
	writeSession(t, dir, 2, sessionBody(2, "", "/p/a", "idle"))
	writeSession(t, dir, 3, sessionBody(3, "s3", "", "idle"))
	writeSession(t, dir, 4, `{"pid":0,"sessionId":"s4","cwd":"/p/a","status":"idle"}`)
	writeSession(t, dir, 5, sessionBody(5, "s5", "/p/a", "idle"))
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := externalReg(t, dir, func(int) bool { return true }).External()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].PID != 5 {
		t.Fatalf("got %+v, want only pid 5", got)
	}
}

func TestReq001ExternalMissingFolderGivesNothing(t *testing.T) {
	got, err := externalReg(t, filepath.Join(t.TempDir(), "none"), aliveOnly()).External()
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestReq001ExternalHoldsOnlyFiveFields(t *testing.T) {
	typ := reflect.TypeOf(External{})
	if typ.NumField() != 5 {
		t.Fatalf("External has %d fields, want 5", typ.NumField())
	}
	dir := t.TempDir()
	writeSession(t, dir, 7, `{"pid":7,"sessionId":"s7","cwd":"/p/a","status":"waiting","name":"secret","messagingSocketPath":"/tmp/x"}`)
	got, err := externalReg(t, dir, aliveOnly(7)).External()
	if err != nil || len(got) != 1 || got[0].Status != StatusWaiting {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestReq001ExternalReadsNoSourceAsNone(t *testing.T) {
	r, _ := newReg(t, WithExternalSource(nil))
	got, err := r.External()
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestReq001ExternalNeverWritesTheRegistry(t *testing.T) {
	dir := t.TempDir()
	writeSession(t, dir, 9, sessionBody(9, "s9", "/p/a", "idle"))
	r, regDir := newReg(t, WithExternalSource(ClaudeExternals(dir, aliveOnly(9))))
	if _, err := r.External(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(regDir, "sessions.json")); !os.IsNotExist(err) {
		t.Fatalf("External wrote sessions.json: %v", err)
	}
}

func TestReq001DefaultAliveCheck(t *testing.T) {
	if !pidAlive(os.Getpid()) {
		t.Error("the test process reads as dead")
	}
	if pidAlive(0) || pidAlive(-5) {
		t.Error("a non-positive pid reads as alive")
	}
}

// REQ-001 AC-1 and AC-2: statusUpdatedAt in Unix milliseconds reaches
// External.StatusUpdatedAt. Any other value gives the zero time, and the
// session stays listed.
func TestReq001ExternalStatusUpdatedAt(t *testing.T) {
	const ms = 1767225600123
	cases := []struct {
		name  string
		field string
		want  time.Time
	}{
		{"unix milliseconds", fmt.Sprintf(`,"statusUpdatedAt":%d`, ms), time.UnixMilli(ms)},
		{"missing", "", time.Time{}},
		{"zero", `,"statusUpdatedAt":0`, time.Time{}},
		{"negative", `,"statusUpdatedAt":-1`, time.Time{}},
		{"past year 9999", `,"statusUpdatedAt":999999999999999999`, time.Time{}},
		{"string", fmt.Sprintf(`,"statusUpdatedAt":"%d"`, ms), time.Time{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			body := `{"pid":7,"sessionId":"s7","cwd":"/p/a","status":"waiting"` + tc.field + `}`
			writeSession(t, dir, 7, body)
			got, err := externalReg(t, dir, aliveOnly(7)).External()
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0].PID != 7 {
				t.Fatalf("got %+v, want the session listed", got)
			}
			if !got[0].StatusUpdatedAt.Equal(tc.want) {
				t.Fatalf("StatusUpdatedAt = %v, want %v", got[0].StatusUpdatedAt, tc.want)
			}
		})
	}
}

// fakeProber maps a pid to the tty and command line that the probe reports.
type fakeProber struct {
	info  map[int][2]string
	err   error
	calls *int
}

func (f fakeProber) Probe(pid int) (string, string, error) {
	if f.calls != nil {
		*f.calls++
	}
	if f.err != nil {
		return "", "", f.err
	}
	i, ok := f.info[pid]
	if !ok {
		return "", "", errors.New("no such pid")
	}
	return i[0], i[1], nil
}

func probedReg(t *testing.T, dir string, p PIDProber, alive ...int) *Registry {
	t.Helper()
	r, _ := newReg(t, WithExternalSource(ClaudeExternals(dir, aliveOnly(alive...))), WithPIDProber(p))
	return r
}

func TestReq001ExternalHidesASessionOnAnEntryTTY(t *testing.T) {
	dir := t.TempDir()
	writeSession(t, dir, 100, sessionBody(100, "resumed-y", "/p/a", "idle"))
	writeSession(t, dir, 200, sessionBody(200, "other", "/p/b", "idle"))
	p := fakeProber{info: map[int][2]string{
		100: {"ttys001", "claude --session-id sid-a1"},
		200: {"ttys009", "claude"},
	}}
	r := probedReg(t, dir, p, 100, 200)
	e := sample("a1")
	e.TTY = "/dev/ttys001"
	if err := r.Add(e); err != nil {
		t.Fatal(err)
	}
	got, err := r.External()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].SessionID != "other" {
		t.Fatalf("got %+v, want only the session on no entry's tty", got)
	}
}

func TestReq001ExternalKeepsASessionWhenTheProbeFails(t *testing.T) {
	dir := t.TempDir()
	writeSession(t, dir, 100, sessionBody(100, "resumed-y", "/p/a", "idle"))
	r := probedReg(t, dir, fakeProber{err: errors.New("ps failed")}, 100)
	e := sample("a1")
	e.TTY = "/dev/ttys001"
	if err := r.Add(e); err != nil {
		t.Fatal(err)
	}
	got, err := r.External()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %+v, want the session to stay external", got)
	}
}

func TestReq001ExternalKeepsASessionOnTheTTYOfAnExitedEntry(t *testing.T) {
	dir := t.TempDir()
	writeSession(t, dir, 100, sessionBody(100, "later", "/p/a", "idle"))
	p := fakeProber{info: map[int][2]string{100: {"ttys001", "claude"}}}
	r := probedReg(t, dir, p, 100)
	e := sample("a1")
	e.TTY, e.Status = "/dev/ttys001", StatusExited
	if err := r.Add(e); err != nil {
		t.Fatal(err)
	}
	got, err := r.External()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %+v, want the session to stay external", got)
	}
}

func TestReq001ExternalKeepsAProcessThatIsNotClaude(t *testing.T) {
	dir := t.TempDir()
	writeSession(t, dir, 100, sessionBody(100, "y", "/p/a", "idle"))
	p := fakeProber{info: map[int][2]string{100: {"ttys001", "-zsh"}}}
	r := probedReg(t, dir, p, 100)
	e := sample("a1")
	e.TTY = "/dev/ttys001"
	if err := r.Add(e); err != nil {
		t.Fatal(err)
	}
	got, _ := r.External()
	if len(got) != 1 {
		t.Fatalf("got %+v, want the session to stay external", got)
	}
}

func TestReq001ExternalProbesEachFileOnce(t *testing.T) {
	dir := t.TempDir()
	writeSession(t, dir, 100, sessionBody(100, "y", "/p/a", "idle"))
	writeSession(t, dir, 200, sessionBody(200, "z", "/p/b", "idle"))
	calls := 0
	p := fakeProber{info: map[int][2]string{100: {"ttys001", "claude"}, 200: {"ttys002", "claude"}}, calls: &calls}
	r := probedReg(t, dir, p, 100, 200)
	e := sample("a1")
	e.TTY = "/dev/ttys001"
	if err := r.Add(e); err != nil {
		t.Fatal(err)
	}
	if _, err := r.External(); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("got %d probes, want 2", calls)
	}
}

func TestReq001PsProberParsesTTYAndCommand(t *testing.T) {
	var gotArgs []string
	p := psProber{run: func(name string, args ...string) ([]byte, error) {
		gotArgs = append([]string{name}, args...)
		return []byte("ttys003 claude --session-id abc\n"), nil
	}}
	tty, cmd, err := p.Probe(4242)
	if err != nil || tty != "ttys003" || cmd != "claude --session-id abc" {
		t.Fatalf("got %q %q %v", tty, cmd, err)
	}
	want := []string{"ps", "-o", "tty=,command=", "-p", "4242"}
	if !reflect.DeepEqual(gotArgs, want) {
		t.Fatalf("got args %v, want %v", gotArgs, want)
	}
	if _, _, err := p.Probe(0); err == nil {
		t.Fatal("want an error for pid 0")
	}
}

func TestReq003AnExitedRowHidesNoExternalSession(t *testing.T) {
	dir := t.TempDir()
	writeSession(t, dir, 100, sessionBody(100, "sid-a1", "/p/a", "idle"))
	r := externalReg(t, dir, aliveOnly(100))
	e := sample("a1")
	e.Status = StatusExited
	if err := r.Add(e); err != nil {
		t.Fatal(err)
	}
	got, err := r.External()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].SessionID != "sid-a1" {
		t.Fatalf("got %+v, want the file for sid-a1", got)
	}
}

func TestReq003ALiveRowHidesItsSession(t *testing.T) {
	for _, st := range []Status{StatusRunning, StatusWaiting} {
		dir := t.TempDir()
		writeSession(t, dir, 100, sessionBody(100, "sid-a1", "/p/a", "idle"))
		r := externalReg(t, dir, aliveOnly(100))
		e := sample("a1")
		e.Status = st
		if err := r.Add(e); err != nil {
			t.Fatal(err)
		}
		got, err := r.External()
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 0 {
			t.Fatalf("%s: got %+v, want none", st, got)
		}
	}
}
