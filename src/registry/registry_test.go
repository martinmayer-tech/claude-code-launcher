package registry

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var fixedNow = time.Date(2026, 11, 23, 1, 0, 0, 0, time.UTC)

func newReg(t *testing.T, opts ...Option) (*Registry, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "ccl")
	opts = append([]Option{WithClock(func() time.Time { return fixedNow }), WithExternalSource(nil), WithPIDProber(nil)}, opts...)
	return Open(dir, opts...), dir
}

func sample(name string) Entry {
	return Entry{
		Name: name, RepoPath: "/repo/" + name, SessionID: "sid-" + name,
		WindowID: "w-" + name, TTY: "/dev/ttys00" + name[len(name)-1:],
		Status: StatusRunning,
	}
}

// REQ-001: durable store.

func TestReq001RoundTrip(t *testing.T) {
	r, dir := newReg(t)
	for _, n := range []string{"a1", "b2"} {
		if err := r.Add(sample(n)); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Open(dir).List()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "a1" || got[1].Name != "b2" {
		t.Fatalf("got %+v", got)
	}
	want := sample("a1")
	want.CreatedAt, want.UpdatedAt = fixedNow, fixedNow
	if got[0] != want {
		t.Fatalf("got %+v want %+v", got[0], want)
	}
}

func TestReq001FirstRunLoadsEmpty(t *testing.T) {
	r, dir := newReg(t)
	got, err := r.List()
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("List must not create the folder")
	}
}

func TestReq001PrivateModes(t *testing.T) {
	r, dir := newReg(t)
	if err := r.Add(sample("a1")); err != nil {
		t.Fatal(err)
	}
	assertMode(t, dir, 0o700)
	assertMode(t, filepath.Join(dir, fileName), 0o600)
}

func TestReq001LoosePermissionsAreTightened(t *testing.T) {
	r, dir := newReg(t)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := r.Add(sample("a1")); err != nil {
		t.Fatal(err)
	}
	assertMode(t, dir, 0o700)
}

func TestReq001UnknownSchemaFailsAndStaysUnchanged(t *testing.T) {
	for _, content := range []string{
		`{"schemaVersion":2,"sessions":[]}`,
		`{"sessions":[]}`,
		`not json`,
	} {
		r, dir := newReg(t)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, fileName)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := r.List(); err == nil {
			t.Fatalf("List accepted %q", content)
		}
		if err := r.Add(sample("a1")); err == nil {
			t.Fatalf("Add accepted %q", content)
		}
		b, _ := os.ReadFile(path)
		if string(b) != content {
			t.Fatalf("file changed: %q", b)
		}
	}
}

func TestReq001SchemaVersionError(t *testing.T) {
	r, dir := newReg(t)
	_ = os.MkdirAll(dir, 0o700)
	_ = os.WriteFile(filepath.Join(dir, fileName), []byte(`{"schemaVersion":2,"sessions":[]}`), 0o600)
	if _, err := r.List(); !errors.Is(err, ErrSchemaVersion) {
		t.Fatalf("got %v", err)
	}
}

func TestReq001DefaultDir(t *testing.T) {
	t.Setenv("HOME", "/home/x")
	d, err := DefaultDir()
	if err != nil || d != "/home/x/Library/Application Support/ccl" {
		t.Fatalf("got %q, %v", d, err)
	}
}

func assertMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := fi.Mode().Perm(); got != want {
		t.Fatalf("%s mode %o want %o", path, got, want)
	}
}

// REQ-002: safe writes.

func TestReq002CrashKeepsOldFile(t *testing.T) {
	crash := false
	r, dir := newReg(t, withBeforeRename(func() error {
		if crash {
			return errors.New("injected crash")
		}
		return nil
	}))
	if err := r.Add(sample("a1")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, fileName)
	before, _ := os.ReadFile(path)
	crash = true
	if err := r.Add(sample("b2")); err == nil {
		t.Fatal("expected the injected crash")
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("the old file changed")
	}
	names := dirNames(t, dir)
	if len(names) != 2 || names[0] != fileName || names[1] != lockName {
		t.Fatalf("unexpected files %v", names)
	}
}

func TestReq002StaleTempFileIsIgnored(t *testing.T) {
	r, dir := newReg(t)
	if err := r.Add(sample("a1")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, fileName+".tmp-dead"), []byte("junk"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := r.List()
	if err != nil || len(got) != 1 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestReq002ConcurrentWritersLoseNoEntry(t *testing.T) {
	_, dir := newReg(t)
	const n = 20
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs <- Open(dir).Add(Entry{Name: fmt.Sprintf("s%02d", i)})
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	got, err := Open(dir).List()
	if err != nil || len(got) != n {
		t.Fatalf("got %d entries, %v", len(got), err)
	}
}

func TestReq002UnwritableFolderFails(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	r := Open(filepath.Join(blocker, "ccl"))
	if err := r.Add(sample("a1")); err == nil {
		t.Fatal("expected an error")
	}
}

func dirNames(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range es {
		names = append(names, e.Name())
	}
	return names
}

// REQ-004: registry API.

func TestReq004AddAndListSorted(t *testing.T) {
	r, _ := newReg(t)
	for _, n := range []string{"zed", "abe"} {
		if err := r.Add(Entry{Name: n}); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := r.List()
	if len(got) != 2 || got[0].Name != "abe" || got[1].Name != "zed" {
		t.Fatalf("got %+v", got)
	}
	if !got[0].CreatedAt.Equal(fixedNow) || !got[0].UpdatedAt.Equal(fixedNow) {
		t.Fatalf("timestamps %v %v", got[0].CreatedAt, got[0].UpdatedAt)
	}
	if got[0].Status != StatusUnknown {
		t.Fatalf("default status %q", got[0].Status)
	}
}

func TestReq004DuplicateAndMissingNames(t *testing.T) {
	r, dir := newReg(t)
	if err := r.Add(sample("a1")); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(dir, fileName))
	if err := r.Add(sample("a1")); !errors.Is(err, ErrExists) {
		t.Fatalf("duplicate: %v", err)
	}
	if err := r.Add(Entry{}); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("empty name: %v", err)
	}
	if err := r.Update("b2", func(*Entry) {}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update: %v", err)
	}
	if err := r.Remove("b2"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("remove: %v", err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, fileName))
	if string(before) != string(after) {
		t.Fatal("a failed call changed the file")
	}
}

func TestReq004UpdateAndRemove(t *testing.T) {
	later := fixedNow.Add(time.Hour)
	now := fixedNow
	r, _ := newReg(t, WithClock(func() time.Time { return now }))
	if err := r.Add(sample("a1")); err != nil {
		t.Fatal(err)
	}
	now = later
	err := r.Update("a1", func(e *Entry) {
		e.Status = StatusExited
		e.Name = "renamed"
		e.CreatedAt = later
	})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := r.List()
	if len(got) != 1 || got[0].Name != "a1" || got[0].Status != StatusExited {
		t.Fatalf("got %+v", got)
	}
	if !got[0].UpdatedAt.Equal(later) || !got[0].CreatedAt.Equal(fixedNow) {
		t.Fatalf("timestamps %v %v", got[0].CreatedAt, got[0].UpdatedAt)
	}
	if err := r.Remove("a1"); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.List(); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestReq004HandleReadsFreshState(t *testing.T) {
	r1, dir := newReg(t)
	r2 := Open(dir)
	if err := r1.Add(sample("a1")); err != nil {
		t.Fatal(err)
	}
	if err := r2.Add(sample("b2")); err != nil {
		t.Fatal(err)
	}
	if got, _ := r1.List(); len(got) != 2 {
		t.Fatalf("got %+v", got)
	}
}

func TestReq004DefaultClock(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ccl")
	r := Open(dir)
	if err := r.Add(Entry{Name: "a1"}); err != nil {
		t.Fatal(err)
	}
	got, _ := r.List()
	if got[0].CreatedAt.IsZero() {
		t.Fatal("default clock did not set a time")
	}
}

func TestReq003EntryWithoutRemoteControlFieldReadsFalse(t *testing.T) {
	dir := t.TempDir()
	old := `{"schemaVersion":1,"sessions":[{"name":"a","repoPath":"/a","sessionId":"s","windowId":"1","tty":"","status":"running","hub":false,"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}]}`
	if err := os.WriteFile(filepath.Join(dir, "sessions.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	r := Open(dir)
	list, err := r.List()
	if err != nil || len(list) != 1 || list[0].RemoteControl {
		t.Fatalf("got %+v, %v", list, err)
	}
	if err := r.Update("a", func(e *Entry) { e.RemoteControl = true }); err != nil {
		t.Fatal(err)
	}
	list, _ = r.List()
	if !list[0].RemoteControl {
		t.Fatalf("got %+v", list)
	}
}

func TestReq003EntryWithAHubKeyLoadsAndSavesWithoutIt(t *testing.T) {
	dir := t.TempDir()
	old := `{"schemaVersion":1,"sessions":[{"name":"a","repoPath":"/a","sessionId":"s","windowId":"1","tty":"","status":"running","hub":true,"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}]}`
	if err := os.WriteFile(filepath.Join(dir, "sessions.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	r := Open(dir)
	if err := r.Update("a", func(e *Entry) { e.TTY = "/dev/ttys001" }); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "sessions.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), `"hub"`) || !strings.Contains(string(b), `"a"`) {
		t.Fatalf("saved file %s", b)
	}
}

func TestReq002RemoveByRepoPath(t *testing.T) {
	r, _ := newReg(t)
	hub := sample("hub")
	hub.RepoPath = "/x/hub"
	for _, e := range []Entry{hub, sample("api")} {
		if err := r.Add(e); err != nil {
			t.Fatal(err)
		}
	}
	n, err := r.RemoveByRepoPath("/x/hub")
	if err != nil || n != 1 {
		t.Fatalf("removed %d, err %v", n, err)
	}
	got, err := r.List()
	if err != nil || len(got) != 1 || got[0].Name != "api" {
		t.Fatalf("entries %+v, err %v", got, err)
	}
}

func TestReq002RemoveByRepoPathUnknownPath(t *testing.T) {
	r, _ := newReg(t)
	if err := r.Add(sample("api")); err != nil {
		t.Fatal(err)
	}
	n, err := r.RemoveByRepoPath("/y")
	if err != nil || n != 0 {
		t.Fatalf("removed %d, err %v", n, err)
	}
	got, _ := r.List()
	if len(got) != 1 {
		t.Fatalf("entries %+v", got)
	}
}
