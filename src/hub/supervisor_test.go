package hub

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
)

var baseTime = time.Date(2026, 11, 24, 3, 0, 0, 0, time.UTC)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

type supEnv struct {
	*env
	sup    *Supervisor
	clk    *clock
	health string
	locks  int
	frees  int
}

func newSupEnv(t *testing.T) *supEnv {
	t.Helper()
	e := newEnv(t)
	s := &supEnv{env: e, clk: &clock{t: baseTime}}
	dir := filepath.Join(filepath.Dir(e.dir), "ccl")
	s.health = filepath.Join(dir, "hub-health.json")
	s.sup = &Supervisor{
		Hub: e.st, Dir: dir, Now: s.clk.now,
		Lock: func() (func(), error) {
			s.locks++
			return func() { s.frees++ }, nil
		},
		JobOpen: func() (bool, error) { return false, nil },
	}
	return s
}

func (s *supEnv) readHealth(t *testing.T) Health {
	t.Helper()
	b, err := os.ReadFile(s.health)
	if err != nil {
		t.Fatal(err)
	}
	var h Health
	if err := json.Unmarshal(b, &h); err != nil {
		t.Fatalf("health file %q: %v", b, err)
	}
	return h
}

// stubHub is a Hub whose start fails or succeeds on demand.
type stubHub struct {
	running  bool
	runErr   error
	startErr error
	starts   int
}

func (h *stubHub) Running() (bool, error) { return h.running, h.runErr }
func (h *stubHub) Start(context.Context) (Result, error) {
	h.starts++
	return Result{SessionID: "sid"}, h.startErr
}

func TestReq001EnsureReopensAMissingHubOnce(t *testing.T) {
	s := newSupEnv(t)
	res, err := s.sup.Ensure(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != ActionStarted || res.SessionID != fixedID || res.WindowID == "" {
		t.Fatalf("result %+v", res)
	}
	if n := len(s.term.Windows()); n != 1 {
		t.Fatalf("%d windows, want 1", n)
	}
}

func TestReq001EnsureReopensAHubWhoseProcessIsGone(t *testing.T) {
	s := newSupEnv(t)
	first, err := s.sup.Ensure(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	s.proc.running[first.TTY] = false
	s.clk.t = s.clk.t.Add(time.Minute)
	res, err := s.sup.Ensure(context.Background())
	if err != nil || res.Action != ActionStarted {
		t.Fatalf("result %+v, err %v", res, err)
	}
	if n := len(s.term.Windows()); n != 2 {
		t.Fatalf("%d windows, want 2", n)
	}
}

func TestReq001EnsureOpensNothingWhileTheHubRuns(t *testing.T) {
	s := newSupEnv(t)
	first, err := s.sup.Ensure(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	s.proc.running[first.TTY] = true
	res, err := s.sup.Ensure(context.Background())
	if err != nil || res.Action != ActionRunning {
		t.Fatalf("result %+v, err %v", res, err)
	}
	if n := len(s.term.Windows()); n != 1 {
		t.Fatalf("%d windows, want 1", n)
	}
}

func TestReq001EnsureReportsTheRaceLoserAsRunning(t *testing.T) {
	s := newSupEnv(t)
	s.st.beforeAdd = func() {
		if err := s.reg.Add(registry.Entry{Name: "hub", Hub: true, SessionID: "other", TTY: "/dev/ttys900"}); err != nil {
			t.Error(err)
		}
	}
	res, err := s.sup.Ensure(context.Background())
	if err != nil || res.Action != ActionRunning {
		t.Fatalf("result %+v, err %v", res, err)
	}
}

func TestReq001EnsureReturnsAHubCheckError(t *testing.T) {
	s := newSupEnv(t)
	s.sup.Hub = &stubHub{runErr: errors.New("ps failed")}
	if _, err := s.sup.Ensure(context.Background()); err == nil || !strings.Contains(err.Error(), "ps failed") {
		t.Fatalf("error = %v", err)
	}
}

func TestReq001FourthCheckWritesStoppedAndOpensNothing(t *testing.T) {
	s := newSupEnv(t)
	for i := 0; i < 3; i++ {
		if _, err := s.sup.Ensure(context.Background()); err != nil {
			t.Fatalf("start %d: %v", i+1, err)
		}
		s.clk.t = s.clk.t.Add(time.Minute)
	}
	res, err := s.sup.Ensure(context.Background())
	if err != nil || res.Action != ActionStopped {
		t.Fatalf("result %+v, err %v", res, err)
	}
	if n := len(s.term.Windows()); n != 3 {
		t.Fatalf("%d windows, want 3", n)
	}
	h := s.readHealth(t)
	if h.State != StateStopped || !strings.Contains(h.Detail, "ccl hub start") || len(h.Starts) != 3 {
		t.Fatalf("health %+v", h)
	}
}

func TestReq002FailedStartsCount(t *testing.T) {
	s := newSupEnv(t)
	stub := &stubHub{startErr: errors.New("no window")}
	s.sup.Hub = stub
	for i := 0; i < 3; i++ {
		if _, err := s.sup.Ensure(context.Background()); err == nil {
			t.Fatalf("start %d error = nil, want the start error", i+1)
		}
	}
	if res, err := s.sup.Ensure(context.Background()); err != nil || res.Action != ActionStopped {
		t.Fatalf("fourth result %+v, err %v, want ActionStopped", res, err)
	}
	if stub.starts != 3 {
		t.Fatalf("%d starts, want 3", stub.starts)
	}
}

func TestReq002OldStartsExpire(t *testing.T) {
	s := newSupEnv(t)
	for i := 0; i < 3; i++ {
		if _, err := s.sup.Ensure(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	s.clk.t = s.clk.t.Add(11 * time.Minute)
	res, err := s.sup.Ensure(context.Background())
	if err != nil || res.Action != ActionStarted {
		t.Fatalf("result %+v, err %v", res, err)
	}
	if h := s.readHealth(t); len(h.Starts) != 1 || h.State != StateOK || h.Detail != "" {
		t.Fatalf("health %+v", h)
	}
}

func TestReq002RunningHubWritesOKAndKeepsStarts(t *testing.T) {
	s := newSupEnv(t)
	var lastTTY string
	for i := 0; i < 3; i++ {
		res, err := s.sup.Ensure(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		lastTTY = res.TTY
	}
	_, _ = s.sup.Ensure(context.Background())
	if h := s.readHealth(t); h.State != StateStopped {
		t.Fatalf("health %+v, want stopped", h)
	}
	s.proc.running[lastTTY] = true
	res, err := s.sup.Ensure(context.Background())
	if err != nil || res.Action != ActionRunning {
		t.Fatalf("result %+v, err %v", res, err)
	}
	if h := s.readHealth(t); h.State != StateOK || h.Detail != "" || len(h.Starts) != 3 {
		t.Fatalf("health %+v", h)
	}
}

func TestReq002BadHealthFileCountsAsEmpty(t *testing.T) {
	s := newSupEnv(t)
	_ = os.MkdirAll(filepath.Dir(s.health), 0o700)
	for _, body := range []string{"not json", `{"schemaVersion":9,"starts":["2026-11-24T02:59:00Z","2026-11-24T02:59:01Z","2026-11-24T02:59:02Z"]}`} {
		if err := os.WriteFile(s.health, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		res, err := s.sup.Ensure(context.Background())
		if err != nil || res.Action != ActionStarted {
			t.Fatalf("body %q: result %+v, err %v", body, res, err)
		}
		if h := s.readHealth(t); h.SchemaVersion != 1 || len(h.Starts) != 1 {
			t.Fatalf("health %+v", h)
		}
		s.proc.running = map[string]bool{}
	}
}

func TestReq002HealthFileModeAndContent(t *testing.T) {
	s := newSupEnv(t)
	if _, err := s.sup.Ensure(context.Background()); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]os.FileMode{s.health: 0o600, filepath.Dir(s.health): 0o700} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != want {
			t.Fatalf("%s mode %v, err %v, want %v", path, info.Mode().Perm(), err, want)
		}
	}
	b, _ := os.ReadFile(s.health)
	if strings.Contains(strings.ToLower(string(b)), "http") {
		t.Fatalf("health file holds a URL: %s", b)
	}
}

func TestReq002UnwritableHealthFolderFailsBeforeAnyStart(t *testing.T) {
	s := newSupEnv(t)
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s.sup.Dir = filepath.Join(blocker, "ccl")
	if _, err := s.sup.Ensure(context.Background()); err == nil {
		t.Fatal("Ensure must fail when it cannot record the start")
	}
	if n := len(s.term.Windows()); n != 0 {
		t.Fatalf("%d windows, want 0", n)
	}
}

func TestReq003HeldLockSkips(t *testing.T) {
	s := newSupEnv(t)
	s.sup.Lock = func() (func(), error) { return nil, lifecycle.ErrLocked }
	res, err := s.sup.Ensure(context.Background())
	if err != nil || res.Action != ActionSkipped || res.Reason != "update job running" {
		t.Fatalf("result %+v, err %v", res, err)
	}
	if n := len(s.term.Windows()); n != 0 {
		t.Fatalf("%d windows, want 0", n)
	}
	if _, err := os.Stat(s.health); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a skip must write no health file: %v", err)
	}
}

func TestReq003OpenJobSkips(t *testing.T) {
	s := newSupEnv(t)
	s.sup.JobOpen = func() (bool, error) { return true, nil }
	res, err := s.sup.Ensure(context.Background())
	if err != nil || res.Action != ActionSkipped || res.Reason != "a job is open" {
		t.Fatalf("result %+v, err %v", res, err)
	}
	if n := len(s.term.Windows()); n != 0 {
		t.Fatalf("%d windows, want 0", n)
	}
	if s.locks != 1 || s.frees != 1 {
		t.Fatalf("locks %d, frees %d, want 1 and 1", s.locks, s.frees)
	}
}

func TestReq003LockIsReleasedOnEveryPath(t *testing.T) {
	s := newSupEnv(t)
	_, _ = s.sup.Ensure(context.Background())
	s.sup.JobOpen = func() (bool, error) { return false, errors.New("bad job file") }
	if _, err := s.sup.Ensure(context.Background()); err == nil {
		t.Fatal("a job read error must fail Ensure")
	}
	s.sup.Lock = func() (func(), error) { return nil, errors.New("disk full") }
	if _, err := s.sup.Ensure(context.Background()); err == nil || !strings.Contains(err.Error(), "disk full") {
		t.Fatalf("error = %v", err)
	}
	if s.locks != 2 || s.frees != 2 {
		t.Fatalf("locks %d, frees %d, want 2 and 2", s.locks, s.frees)
	}
}

func TestReq001RunningMatchesStart(t *testing.T) {
	s := newSupEnv(t)
	if ok, err := s.st.Running(); err != nil || ok {
		t.Fatalf("no hub: running %v, err %v", ok, err)
	}
	if err := s.reg.Add(registry.Entry{Name: "hub", RepoPath: "/r", SessionID: "x"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.st.Running(); !errors.Is(err, ErrNameInUse) {
		t.Fatalf("plain session named hub: err = %v, want ErrNameInUse", err)
	}
}

func TestReq001TwoHoursOpenAtMostThreeWindows(t *testing.T) {
	s := newSupEnv(t)
	for i := 0; i < 120; i++ {
		if _, err := s.sup.Ensure(context.Background()); err != nil {
			t.Fatalf("minute %d: %v", i, err)
		}
		s.clk.t = s.clk.t.Add(time.Minute)
	}
	if n := len(s.term.Windows()); n != 3 {
		t.Fatalf("%d windows over 2 hours, want 3", n)
	}
}

func TestReq001TimeDoesNotClearTheStoppedState(t *testing.T) {
	s := newSupEnv(t)
	stub := &stubHub{}
	s.sup.Hub = stub
	for i := 0; i < 4; i++ {
		if _, err := s.sup.Ensure(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	s.clk.t = s.clk.t.Add(11 * time.Minute)
	res, err := s.sup.Ensure(context.Background())
	if err != nil || res.Action != ActionStopped || stub.starts != 3 {
		t.Fatalf("result %+v, err %v, %d starts", res, err, stub.starts)
	}
	if h := s.readHealth(t); h.State != StateStopped {
		t.Fatalf("health %+v", h)
	}
}

func TestReq002ClearStoppedResetsTheStateAndTheStarts(t *testing.T) {
	s := newSupEnv(t)
	for i := 0; i < 4; i++ {
		if _, err := s.sup.Ensure(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if err := ClearStopped(s.sup.Dir); err != nil {
		t.Fatal(err)
	}
	if h := s.readHealth(t); h.State != StateOK || h.Detail != "" || len(h.Starts) != 0 {
		t.Fatalf("health %+v", h)
	}
	res, err := s.sup.Ensure(context.Background())
	if err != nil || res.Action != ActionStarted {
		t.Fatalf("result %+v, err %v", res, err)
	}
}

func TestReq002ClearStoppedLeavesAnOKFileAlone(t *testing.T) {
	s := newSupEnv(t)
	if _, err := s.sup.Ensure(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := ClearStopped(s.sup.Dir); err != nil {
		t.Fatal(err)
	}
	if h := s.readHealth(t); len(h.Starts) != 1 {
		t.Fatalf("health %+v", h)
	}
	if err := ClearStopped(filepath.Join(t.TempDir(), "none")); err != nil {
		t.Fatalf("missing file: %v", err)
	}
}
