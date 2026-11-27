package terminal

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

const (
	uuidKeep  = "11111111-1111-4111-8111-111111111111"
	uuidStale = "22222222-2222-4222-8222-222222222222"
	uuidYoung = "33333333-3333-4333-8333-333333333333"
)

func writeAged(t *testing.T, dir, name string, age time.Duration) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	when := time.Now().Add(-age)
	if err := os.Chtimes(p, when, when); err != nil {
		t.Fatal(err)
	}
	return p
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func TestReq001PruneLaunchersRemovesOnlyStaleOnes(t *testing.T) {
	dir := t.TempDir()
	keep := writeAged(t, dir, "launcher-"+uuidKeep+".sh", time.Hour)
	stale := writeAged(t, dir, "launcher-"+uuidStale+".sh", time.Hour)
	young := writeAged(t, dir, "launcher-"+uuidYoung+".sh", time.Second)
	other := writeAged(t, dir, "open.applescript", time.Hour)
	odd := writeAged(t, dir, "launcher-not-a-uuid.sh", time.Hour)

	removed, err := PruneLaunchers(dir, map[string]bool{uuidKeep: true}, time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 1 || removed[0] != stale {
		t.Fatalf("removed %v, want only %s", removed, stale)
	}
	if exists(stale) {
		t.Fatal("stale launcher stays")
	}
	for _, p := range []string{keep, young, other, odd} {
		if !exists(p) {
			t.Fatalf("%s was removed", p)
		}
	}
}

func TestReq001PruneLaunchersSkipsSymlinkAndMissingDir(t *testing.T) {
	dir := t.TempDir()
	target := writeAged(t, t.TempDir(), "target", time.Hour)
	link := filepath.Join(dir, "launcher-"+uuidStale+".sh")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	removed, err := PruneLaunchers(dir, nil, time.Now())
	if err != nil || len(removed) != 0 {
		t.Fatalf("removed %v, err %v", removed, err)
	}
	if !exists(link) || !exists(target) {
		t.Fatal("the prune followed or removed a symlink")
	}
	if removed, err := PruneLaunchers(filepath.Join(dir, "none"), nil, time.Now()); err != nil || len(removed) != 0 {
		t.Fatalf("missing folder: %v, %v", removed, err)
	}
}

func TestReq001LauncherUUID(t *testing.T) {
	if got, ok := LauncherUUID(Title("api", uuidKeep)); !ok || got != uuidKeep {
		t.Fatalf("%q %v", got, ok)
	}
	if _, ok := LauncherUUID("zsh"); ok {
		t.Fatal("a plain title has no uuid")
	}
}
