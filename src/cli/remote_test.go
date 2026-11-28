package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/projects"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/resume"
)

// seedProject adds a project to the data folder and sets its setting.
func seedProject(t *testing.T, data, name, path string, on bool) *projects.Store {
	t.Helper()
	s := &projects.Store{Dir: filepath.Join(data, "projects")}
	if err := s.Add(name, path); err != nil {
		t.Fatal(err)
	}
	if on {
		if err := s.SetRemoteControl(name, true); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func launcherOf(t *testing.T, e *openEnv) string {
	t.Helper()
	wins := e.term.Windows()
	if len(wins) != 1 {
		t.Fatalf("%d windows", len(wins))
	}
	body, err := os.ReadFile(wins[0].Launcher)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestReq003OpenWithSettingOnPassesTheFlag(t *testing.T) {
	e := newOpenEnv(t)
	repo := gitRepo(t, t.TempDir(), "app")
	seedProject(t, e.data, "app", repo, true)
	if _, errOut, code := run("open", "app"); code != 0 {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if body := launcherOf(t, e); !strings.Contains(body, "--remote-control") {
		t.Fatalf("launcher lacks the flag:\n%s", body)
	}
	entries, _ := e.reg.List()
	if len(entries) != 1 || !entries[0].RemoteControl {
		t.Fatalf("entries %+v", entries)
	}
}

func TestReq003OpenWithNoSettingFileOmitsTheFlag(t *testing.T) {
	e := newOpenEnv(t)
	repo := gitRepo(t, t.TempDir(), "app")
	seedProject(t, e.data, "app", repo, false)
	if _, errOut, code := run("open", "app"); code != 0 {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if body := launcherOf(t, e); strings.Contains(body, "--remote-control") {
		t.Fatalf("launcher holds the flag:\n%s", body)
	}
}

func TestReq003SettingChangeAppliesToTheNextOpen(t *testing.T) {
	e := newOpenEnv(t)
	repo := gitRepo(t, t.TempDir(), "app")
	seedProject(t, e.data, "app", repo, false)
	if _, _, code := run("open", "app"); code != 0 {
		t.Fatal("first open failed")
	}
	if _, _, code := run("project", "set", "app", "remote-control", "on"); code != 0 {
		t.Fatal("set failed")
	}
	if _, _, code := run("open", "app", "--name", "second"); code != 0 {
		t.Fatal("second open failed")
	}
	wins := e.term.Windows()
	if len(wins) != 2 {
		t.Fatalf("%d windows", len(wins))
	}
	first, _ := os.ReadFile(wins[0].Launcher)
	second, _ := os.ReadFile(wins[1].Launcher)
	if strings.Contains(string(first), "--remote-control") || !strings.Contains(string(second), "--remote-control") {
		t.Fatalf("first:\n%s\nsecond:\n%s", first, second)
	}
}

func TestReq003ResumeFollowsTheCurrentSetting(t *testing.T) {
	env := newResumeEnv(t)
	env.transcript(t, "abc-123", "Work", time.Minute)
	s := &projects.Store{Dir: filepath.Join(env.data, "projects")}
	if err := s.SetRemoteControl("proj", true); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := run("resume", "proj", "abc", "--name", "api"); code != 0 {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	body, _ := os.ReadFile(env.term.Windows()[0].Launcher)
	if !strings.Contains(string(body), "'--remote-control' 'api'") {
		t.Fatalf("launcher lacks the flag:\n%s", body)
	}
	if err := s.SetRemoteControl("proj", false); err != nil {
		t.Fatal(err)
	}
	if err := env.reg.Update("api", func(e *registry.Entry) { e.WindowID = "gone"; e.TTY = "" }); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := run("resume", "proj", "abc", "--name", "api2"); code != 0 {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	body, _ = os.ReadFile(env.term.Windows()[1].Launcher)
	if strings.Contains(string(body), "--remote-control") {
		t.Fatalf("second resume holds the flag:\n%s", body)
	}
}

type recordingReopener struct{ got []resume.Request }

func (r *recordingReopener) Resume(_ context.Context, req resume.Request) (resume.Result, error) {
	r.got = append(r.got, req)
	return resume.Result{}, nil
}

func TestReq003RestoreFollowsTheProjectSetting(t *testing.T) {
	data := t.TempDir()
	saved := projectDataDir
	projectDataDir = func() (string, error) { return data, nil }
	t.Cleanup(func() { projectDataDir = saved })
	seedProject(t, data, "on", "/work/on", true)
	seedProject(t, data, "off", "/work/off", false)
	inner := &recordingReopener{}
	r := settingReopener{inner: inner}
	for _, repo := range []string{"/work/on", "/work/off", "/work/none", "/work/hub"} {
		if _, err := r.Resume(context.Background(), resume.Request{Repo: repo, RemoteControl: repo == "/work/hub"}); err != nil {
			t.Fatal(err)
		}
	}
	want := []bool{true, false, false, true}
	for i, req := range inner.got {
		if req.RemoteControl != want[i] {
			t.Errorf("repo %s: RemoteControl %v, want %v", req.Repo, req.RemoteControl, want[i])
		}
	}
	var _ lifecycle.Reopener = r
}

func TestReq003UnreadableProjectStoreMeansOff(t *testing.T) {
	saved := projectDataDir
	projectDataDir = func() (string, error) { return "", os.ErrNotExist }
	t.Cleanup(func() { projectDataDir = saved })
	if remoteControlFor("/work/app") {
		t.Fatal("an unreadable store turned the flag on")
	}
}

func TestReq002SetTurnsTheSettingOnAndOff(t *testing.T) {
	e := newProjectEnv(t, "")
	seedProject(t, e.data, "app", "/work/app", false)
	out, errOut, code := run("project", "set", "app", "remote-control", "on")
	if code != 0 || errOut != "" || !strings.Contains(out, "app") || !strings.Contains(out, "on") {
		t.Fatalf("code %d, out %q, stderr %q", code, out, errOut)
	}
	b, _ := os.ReadFile(filepath.Join(e.data, "projects", "app", "remote-control"))
	if strings.TrimSpace(string(b)) != "on" {
		t.Fatalf("file %q", b)
	}
	if _, _, code := run("project", "set", "app", "remote-control", "off"); code != 0 {
		t.Fatal("off failed")
	}
	b, _ = os.ReadFile(filepath.Join(e.data, "projects", "app", "remote-control"))
	if strings.TrimSpace(string(b)) != "off" {
		t.Fatalf("file %q", b)
	}
}

func TestReq002SetRejectsBadInputAndWritesNothing(t *testing.T) {
	e := newProjectEnv(t, "")
	seedProject(t, e.data, "app", "/work/app", false)
	cases := map[string][]string{
		"bad value": {"project", "set", "app", "remote-control", "maybe"},
		"bad key":   {"project", "set", "app", "colour", "on"},
		"too few":   {"project", "set", "app", "remote-control"},
		"too many":  {"project", "set", "app", "remote-control", "on", "x"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			if _, _, code := run(args...); code != 2 {
				t.Fatalf("code %d, want 2", code)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(e.data, "projects", "app", "remote-control")); err == nil {
		t.Fatal("a failed set wrote the file")
	}
}

func TestReq002SetUnknownProjectNamesTheProject(t *testing.T) {
	newProjectEnv(t, "")
	_, errOut, code := run("project", "set", "ghost", "remote-control", "on")
	if code != 1 || !strings.Contains(errOut, "ghost") || !strings.Contains(errOut, "ccl project list") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	_, errOut, code = run("project", "set", "../x", "remote-control", "on")
	if code != 2 {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

func TestReq004ListShowsTheFlag(t *testing.T) {
	e := newListEnv(t)
	e.add(t, "api", false, true)
	if err := registry.Open(e.dir).Update("api", func(x *registry.Entry) { x.RemoteControl = true }); err != nil {
		t.Fatal(err)
	}
	e.add(t, "web", false, true)
	out, _, code := run("list")
	if code != 0 || !strings.Contains(out, "RC") {
		t.Fatalf("code %d, out %q", code, out)
	}
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "api") && !strings.Contains(line, " on "):
			t.Errorf("api row lacks on: %q", line)
		case strings.HasPrefix(line, "web") && strings.Contains(line, " on "):
			t.Errorf("web row holds on: %q", line)
		}
	}
	jsonOut, _, _ := run("list", "--json")
	var got struct {
		Sessions []struct {
			Name          string
			RemoteControl bool
		}
	}
	if err := json.Unmarshal([]byte(jsonOut), &got); err != nil || len(got.Sessions) != 2 || !got.Sessions[0].RemoteControl || got.Sessions[1].RemoteControl {
		t.Fatalf("json %q: %v", jsonOut, err)
	}
}

func TestReq004ProjectListShowsTheSetting(t *testing.T) {
	e := newProjectEnv(t, "")
	seedProject(t, e.data, "app", "/work/app", true)
	seedProject(t, e.data, "web", "/work/web", false)
	out, _, code := run("project", "list")
	if code != 0 || !strings.Contains(out, "app  /work/app  remote-control on") || !strings.Contains(out, "web  /work/web  remote-control off") {
		t.Fatalf("code %d, out %q", code, out)
	}
	jsonOut, _, _ := run("project", "list", "--json")
	var got struct{ Projects []projects.Project }
	if err := json.Unmarshal([]byte(jsonOut), &got); err != nil || len(got.Projects) != 2 || !got.Projects[0].RemoteControl || got.Projects[1].RemoteControl {
		t.Fatalf("json %q: %v", jsonOut, err)
	}
}
