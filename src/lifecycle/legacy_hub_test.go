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
}

func (o *orderReopener) Resume(ctx context.Context, req resume.Request) (resume.Result, error) {
	o.order = append(o.order, req.Name)
	return o.inner.Resume(ctx, req)
}

func TestReq003JobFileWithAHubKeyLoadsAsAnOrdinarySession(t *testing.T) {
	r := newRig(t)
	old := `{"schemaVersion":1,"phase":"closed","startedAt":"2026-11-24T01:00:00Z","updatedAt":"2026-11-24T01:00:00Z","sessions":[` +
		`{"name":"x","repoPath":"/repos/x","sessionId":"id-x","state":"closed","detail":"","hub":true},` +
		`{"name":"y","repoPath":"/repos/y","sessionId":"id-y","state":"closed","detail":""}]}`
	if err := os.MkdirAll(r.dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.dir, jobFile), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, err := r.job.Restore(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if rep.Phase != PhaseDone || rep.Count(StateReopened) != 2 {
		t.Fatalf("report = %+v, want both sessions reopened", rep)
	}
}

func TestReq003JobFileHoldsNoHubKey(t *testing.T) {
	r := newRig(t, entry("api", registry.StatusRunning))
	if _, err := r.job.Snapshot(context.Background()); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(r.dir, jobFile))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), `"hub"`) {
		t.Fatalf("job file holds a hub key: %s", b)
	}
}
