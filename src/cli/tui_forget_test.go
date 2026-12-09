package cli

import (
	"strings"
	"testing"
)

func TestReq002DropOldRemovesOnlyOldExitedEntries(t *testing.T) {
	e := newPruneEnv(t)
	if err := (tuiBackend{}).DropOld(); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(listedNames(t, e), ","); got != "live,recent" {
		t.Fatalf("kept %s", got)
	}
}

func TestReq002ForgetRemovesOneExitedEntry(t *testing.T) {
	e := newPruneEnv(t)
	text, err := (tuiBackend{}).Forget("recent")
	if err != nil || text != "removed recent" {
		t.Fatalf("text %q, err %v", text, err)
	}
	if got := strings.Join(listedNames(t, e), ","); got != "live,old" {
		t.Fatalf("kept %s", got)
	}
}

func TestReq002ForgetRefusesALiveOrUnknownEntry(t *testing.T) {
	e := newPruneEnv(t)
	for _, name := range []string{"live", "nobody"} {
		if _, err := (tuiBackend{}).Forget(name); err == nil {
			t.Errorf("Forget(%q) gave no error", name)
		}
	}
	if len(listedNames(t, e)) != 3 {
		t.Fatal("a refused forget removed an entry")
	}
}
