package sessions

import (
	"reflect"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
)

// pruneEnv holds a registry on a temporary folder.
type pruneEnv struct {
	dir string
	now time.Time
}

func (p pruneEnv) add(t *testing.T, name string, status registry.Status, age time.Duration) {
	t.Helper()
	r := registry.Open(p.dir, registry.WithClock(func() time.Time { return p.now.Add(-age) }))
	if err := r.Add(registry.Entry{Name: name, RepoPath: "/work/" + name, Status: status}); err != nil {
		t.Fatal(err)
	}
}

func (p pruneEnv) names(t *testing.T) []string {
	t.Helper()
	list, err := registry.Open(p.dir).List()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range list {
		out = append(out, e.Name)
	}
	return out
}

func TestReq001PruneExitedByAge(t *testing.T) {
	p := pruneEnv{dir: t.TempDir(), now: time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)}
	day := 24 * time.Hour
	p.add(t, "old", registry.StatusExited, 8*day)
	p.add(t, "recent", registry.StatusExited, day)
	p.add(t, "live", registry.StatusRunning, 30*day)
	reg := registry.Open(p.dir)
	entries, err := reg.List()
	if err != nil {
		t.Fatal(err)
	}
	removed, err := PruneExited(reg, entries, 7*day, p.now)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(removed, []string{"old"}) {
		t.Fatalf("removed %v", removed)
	}
	if got := p.names(t); !reflect.DeepEqual(got, []string{"live", "recent"}) {
		t.Fatalf("kept %v", got)
	}
}

func TestReq001PruneExitedRemovesEveryExitedEntryAndNoOtherStatus(t *testing.T) {
	p := pruneEnv{dir: t.TempDir(), now: time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)}
	day := 24 * time.Hour
	p.add(t, "a-old", registry.StatusExited, 8*day)
	p.add(t, "b-recent", registry.StatusExited, day)
	p.add(t, "c-running", registry.StatusRunning, 30*day)
	p.add(t, "d-waiting", registry.StatusWaiting, 30*day)
	p.add(t, "e-lost", registry.StatusWindowLost, 30*day)
	p.add(t, "f-unknown", registry.StatusUnknown, 30*day)
	reg := registry.Open(p.dir)
	entries, _ := reg.List()
	removed, err := PruneExited(reg, entries, 0, p.now)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(removed, []string{"a-old", "b-recent"}) {
		t.Fatalf("removed %v", removed)
	}
	if got := p.names(t); len(got) != 4 {
		t.Fatalf("kept %v", got)
	}
}

func TestReq001PruneExitedSkipsAnEntryThatIsAlreadyGone(t *testing.T) {
	p := pruneEnv{dir: t.TempDir(), now: time.Now()}
	p.add(t, "gone", registry.StatusExited, 0)
	reg := registry.Open(p.dir)
	entries, _ := reg.List()
	if err := reg.Remove("gone"); err != nil {
		t.Fatal(err)
	}
	removed, err := PruneExited(reg, entries, 0, p.now)
	if err != nil || len(removed) != 0 {
		t.Fatalf("removed %v, err %v", removed, err)
	}
}
