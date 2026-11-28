package lifecycle

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/resume"
)

// orderReopener records the order of reopened session names.
type orderReopener struct {
	inner Reopener
	order []string
	rc    map[string]bool
}

func (o *orderReopener) Resume(ctx context.Context, req resume.Request) (resume.Result, error) {
	o.order = append(o.order, req.Name)
	if o.rc == nil {
		o.rc = map[string]bool{}
	}
	o.rc[req.Name] = req.RemoteControl
	return o.inner.Resume(ctx, req)
}

func TestReq003HubClosesWithTheOthersWhenIncluded(t *testing.T) {
	r := newRig(t,
		entry("api", registry.StatusRunning, false),
		entry("hub", registry.StatusRunning, true),
	)
	r.job.IncludeHub = true
	rep, err := r.job.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Sessions) != 2 || rep.Count(StateClosed) != 2 {
		t.Fatalf("report = %+v, want both sessions closed", rep)
	}
	for _, s := range rep.Sessions {
		if s.Hub != (s.Name == "hub") {
			t.Fatalf("session %s has Hub %v", s.Name, s.Hub)
		}
	}
}

func TestReq003HubReopensAfterEveryOtherSession(t *testing.T) {
	r := newRig(t,
		entry("a", registry.StatusRunning, true),
		entry("b", registry.StatusRunning, false),
		entry("c", registry.StatusRunning, false),
	)
	rec := &orderReopener{inner: r.rs}
	r.job.Reopener = rec
	r.job.IncludeHub = true
	if _, err := r.job.Snapshot(context.Background()); err != nil {
		t.Fatal(err)
	}
	rep, err := r.job.Restore(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if rep.Phase != PhaseDone {
		t.Fatalf("phase = %s, want done", rep.Phase)
	}
	want := []string{"b", "c", "a"}
	if len(rec.order) != 3 || rec.order[0] != want[0] || rec.order[1] != want[1] || rec.order[2] != want[2] {
		t.Fatalf("reopen order = %v, want %v", rec.order, want)
	}
}

func TestReq003HubReopensWithRemoteControlAndOthersLeaveItToTheCaller(t *testing.T) {
	r := newRig(t,
		entry("a", registry.StatusRunning, true),
		entry("b", registry.StatusRunning, false),
	)
	rec := &orderReopener{inner: r.rs}
	r.job.Reopener = rec
	r.job.IncludeHub = true
	if _, err := r.job.Snapshot(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := r.job.Restore(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !rec.rc["a"] || rec.rc["b"] {
		t.Fatalf("RemoteControl by name = %v, want hub only", rec.rc)
	}
}

func TestReq003JobFileWithoutHubFieldReadsAsNonHub(t *testing.T) {
	r := newRig(t)
	rec := &orderReopener{inner: r.rs}
	r.job.Reopener = rec
	old := `{"schemaVersion":1,"phase":"closed","startedAt":"2026-11-24T01:00:00Z","updatedAt":"2026-11-24T01:00:00Z","sessions":[` +
		`{"name":"x","repoPath":"/repos/x","sessionId":"id-x","state":"closed","detail":""},` +
		`{"name":"y","repoPath":"/repos/y","sessionId":"id-y","state":"closed","detail":""}]}`
	if err := os.MkdirAll(r.dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.dir, jobFile), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.job.Restore(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(rec.order) != 2 || rec.order[0] != "x" || rec.order[1] != "y" {
		t.Fatalf("reopen order = %v, want list order", rec.order)
	}
}

func TestReq003HubFieldOmittedWhenFalse(t *testing.T) {
	r := newRig(t, entry("api", registry.StatusRunning, false))
	if _, err := r.job.Snapshot(context.Background()); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(r.dir, jobFile))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) == "" || strings.Contains(string(b), `"hub"`) {
		t.Fatalf("job file holds a hub field for a non-hub session: %s", b)
	}
}
