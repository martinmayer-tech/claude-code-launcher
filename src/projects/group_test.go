package projects

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func groupStore(t *testing.T, names ...string) *Store {
	t.Helper()
	s := &Store{Dir: filepath.Join(t.TempDir(), "projects")}
	for _, n := range names {
		if err := s.Add(n, "/tmp/"+n); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func members(t *testing.T, s *Store, group string) []string {
	t.Helper()
	got, err := s.Group(group)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestReq001GroupFileKeepsTheOrder(t *testing.T) {
	s := groupStore(t, "a", "b")
	if err := s.AddGroup("work", []string{"b", "a", "b"}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(filepath.Dir(s.Dir), "groups", "work")
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "b\na\n" {
		t.Fatalf("file %q, %v", data, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v, %v", info.Mode(), err)
	}
}

func TestReq001GroupsListSortsAndMissingFolderIsEmpty(t *testing.T) {
	s := groupStore(t, "a")
	got, err := s.Groups()
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("empty: %v, %v", got, err)
	}
	for _, g := range []string{"z", ".hidden"} {
		if err := s.AddGroup(g, []string{"a"}); err != nil {
			t.Fatal(err)
		}
	}
	got, err = s.Groups()
	want := []Group{{Name: ".hidden", Projects: []string{"a"}}, {Name: "z", Projects: []string{"a"}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestReq001BadAddNamesEachOneAndWritesNothing(t *testing.T) {
	s := groupStore(t, "a")
	if err := s.AddGroup("work", []string{"a"}); err != nil {
		t.Fatal(err)
	}
	err := s.AddGroup("work", []string{"x", "a", "y"})
	if !errors.Is(err, ErrGroupExists) || !errors.Is(err, ErrNotFound) {
		t.Fatalf("err %v", err)
	}
	for _, want := range []string{`"work"`, `"x"`, `"y"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error lacks %s: %v", want, err)
		}
	}
	if got := members(t, s, "work"); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("members %v", got)
	}
	if err := s.AddGroup("new", []string{"x"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown project: %v", err)
	}
	if _, err := s.Group("new"); !errors.Is(err, ErrGroupNotFound) {
		t.Errorf("a failed add wrote a group: %v", err)
	}
}

func TestReq001GroupNamesFollowTheNameRule(t *testing.T) {
	s := groupStore(t, "a")
	for _, bad := range []string{"", ".", "..", "a/b", "../x", strings.Repeat("g", 256)} {
		if err := s.AddGroup(bad, []string{"a"}); !errors.Is(err, ErrInvalidName) {
			t.Errorf("add %q: %v", bad, err)
		}
		if _, err := s.Group(bad); !errors.Is(err, ErrInvalidName) {
			t.Errorf("get %q: %v", bad, err)
		}
		if err := s.RemoveGroup(bad); !errors.Is(err, ErrInvalidName) {
			t.Errorf("remove %q: %v", bad, err)
		}
	}
	if err := s.AddGroup("g", []string{"../a"}); !errors.Is(err, ErrInvalidName) {
		t.Errorf("bad project name: %v", err)
	}
	if err := s.AddGroup(strings.Repeat("g", 255), []string{"a"}); err != nil {
		t.Errorf("longest name: %v", err)
	}
}

func TestReq001BadGroupNameIsCalledAGroupName(t *testing.T) {
	s := groupStore(t, "a")
	err := s.AddGroup("../x", []string{"a"})
	if !errors.Is(err, ErrInvalidName) || err.Error() != `invalid group name: "../x"` {
		t.Fatalf("err %v", err)
	}
}

// Finder writes .DS_Store into a folder that someone opens there.
func TestReq001FinderFileIsNotAGroup(t *testing.T) {
	s := groupStore(t, "a")
	if err := s.AddGroup("work", []string{"a"}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(s.Dir), "groups", ".DS_Store"), []byte("\x00\x01Bud1 a"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := s.Groups()
	if err != nil || len(got) != 1 || got[0].Name != "work" {
		t.Fatalf("got %v, %v", got, err)
	}
	if err := s.AddGroup(".DS_Store", []string{"a"}); !errors.Is(err, ErrInvalidName) {
		t.Errorf("add: %v", err)
	}
}

func TestReq001RemoveGroupKeepsItsProjects(t *testing.T) {
	s := groupStore(t, "a")
	if err := s.AddGroup("work", []string{"a"}); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveGroup("work"); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveGroup("work"); !errors.Is(err, ErrGroupNotFound) {
		t.Errorf("second remove: %v", err)
	}
	if _, err := s.Get("a"); err != nil {
		t.Errorf("project: %v", err)
	}
}

func TestReq001GroupsFollowRenameAndRemove(t *testing.T) {
	s := groupStore(t, "a", "c")
	for _, g := range []string{"work", "solo"} {
		list := []string{"a", "c"}
		if g == "solo" {
			list = []string{"a"}
		}
		if err := s.AddGroup(g, list); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Rename("a", "b"); err != nil {
		t.Fatal(err)
	}
	if got := members(t, s, "work"); !reflect.DeepEqual(got, []string{"b", "c"}) {
		t.Fatalf("after rename %v", got)
	}
	if err := s.Remove("b"); err != nil {
		t.Fatal(err)
	}
	if got := members(t, s, "work"); !reflect.DeepEqual(got, []string{"c"}) {
		t.Fatalf("after remove %v", got)
	}
	if got := members(t, s, "solo"); len(got) != 0 {
		t.Fatalf("an emptied group %v", got)
	}
}

// A file system that ignores case reaches a project under another spelling.
func TestReq001RemoveUnderAnotherSpellingUpdatesGroups(t *testing.T) {
	s := groupStore(t, "demo")
	if _, err := os.Stat(filepath.Join(s.Dir, "DEMO")); err != nil {
		t.Skip("the file system is case-sensitive")
	}
	if err := s.AddGroup("work", []string{"demo"}); err != nil {
		t.Fatal(err)
	}
	if err := s.AddGroup("other", []string{"DEMO"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("add under another spelling: %v", err)
	}
	if err := s.Remove("DEMO"); err != nil {
		t.Fatal(err)
	}
	if got := members(t, s, "work"); len(got) != 0 {
		t.Fatalf("members %v", got)
	}
}

func TestReq001UnreadableGroupsStopARenameBeforeItStarts(t *testing.T) {
	s := groupStore(t, "a")
	if err := os.WriteFile(filepath.Join(filepath.Dir(s.Dir), "groups"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Rename("a", "b"); err == nil {
		t.Fatal("rename passed")
	}
	if err := s.Remove("a"); err == nil {
		t.Fatal("remove passed")
	}
	if _, err := s.Get("a"); err != nil {
		t.Errorf("project changed: %v", err)
	}
}
