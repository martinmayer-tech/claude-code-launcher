package cli

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// recordCommands swaps every registered command for one that records its call,
// and returns a pointer to the list of names that ran.
func recordCommands(t *testing.T) *[]string {
	t.Helper()
	saved := commands
	ran := &[]string{}
	swapped := map[string]Command{}
	for name, c := range saved {
		name := name
		c.Run = func(*Context, []string) error {
			*ran = append(*ran, name)
			return nil
		}
		swapped[name] = c
	}
	commands = swapped
	t.Cleanup(func() { commands = saved })
	return ran
}

func TestReq001EveryCommandAnswersTheThreeHelpForms(t *testing.T) {
	ran := recordCommands(t)
	for name := range commands {
		for _, args := range [][]string{{name, "--help"}, {name, "-h"}, {"help", name}} {
			out, errOut, code := run(args...)
			if code != 0 || errOut != "" {
				t.Errorf("%v: code %d, stderr %q", args, code, errOut)
			}
			for _, want := range []string{"Usage:", "ccl " + name} {
				if !strings.Contains(out, want) {
					t.Errorf("%v: stdout lacks %q:\n%s", args, want, out)
				}
			}
		}
	}
	if len(*ran) != 0 {
		t.Errorf("help ran commands: %v", *ran)
	}
}

func TestReq001EveryCommandHasAPageWithUsageAndDescription(t *testing.T) {
	for name := range commands {
		h, ok := helpPages[name]
		if !ok {
			t.Errorf("command %q has no help page", name)
			continue
		}
		if len(h.Usage) == 0 || h.Description == "" || h.Changes == "" {
			t.Errorf("command %q: page lacks a usage line, a description, or a changes text", name)
		}
		for _, f := range h.Flags {
			if !strings.Contains(strings.Join(h.Usage, "\n"), strings.Fields(f.Name)[0]) {
				t.Errorf("command %q: flag %q is missing from its usage lines", name, f.Name)
			}
		}
	}
}

func TestReq001CommandListForms(t *testing.T) {
	for _, args := range [][]string{{}, {"--help"}, {"-h"}, {"help"}} {
		out, errOut, code := run(args...)
		if code != 0 || errOut != "" || !strings.Contains(out, "Commands:") || !strings.Contains(out, "project") {
			t.Errorf("%v: code %d, stderr %q, stdout %q", args, code, errOut, out)
		}
	}
}

func TestReq001ProjectSubcommandPages(t *testing.T) {
	for _, sub := range []string{"add", "list", "rename", "remove", "set", "root"} {
		a, errA, codeA := run("project", sub, "--help")
		b, _, codeB := run("help", "project", sub)
		if codeA != 0 || codeB != 0 || errA != "" || a != b {
			t.Errorf("project %s: codes %d %d, stderr %q, pages differ: %v", sub, codeA, codeB, errA, a != b)
		}
		if !strings.Contains(a, "ccl project "+sub) {
			t.Errorf("project %s page lacks its usage line:\n%s", sub, a)
		}
	}
}

func TestReq001BareProjectPrintsItsPage(t *testing.T) {
	out, errOut, code := run("project")
	if code != 0 || errOut != "" || !strings.Contains(out, "ccl project add") || !strings.Contains(out, "ccl project set") {
		t.Fatalf("code %d, stderr %q, stdout %q", code, errOut, out)
	}
	via, _, _ := run("project", "--help")
	if out != via {
		t.Errorf("ccl project and ccl project --help differ")
	}
}

func TestReq001HelpPageJSON(t *testing.T) {
	out, _, code := run("--json", "open", "--help")
	var got map[string]any
	if code != 0 || json.Unmarshal([]byte(out), &got) != nil {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	for _, k := range []string{"name", "usage", "description", "changes", "examples"} {
		if _, ok := got[k]; !ok {
			t.Errorf("JSON page lacks %q: %v", k, got)
		}
	}
}

func TestReq001ProjectAddPageSaysItOpensNoWindow(t *testing.T) {
	out, _, _ := run("project", "add", "--help")
	if !strings.Contains(out, "opens no window unless") || strings.Contains(out, "Terminal window") {
		t.Errorf("project add page should say when it opens a window:\n%s", out)
	}
	page, _, _ := run("project", "--help")
	if strings.Contains(page, "opens a new Terminal window") {
		t.Errorf("project page still says add opens a window:\n%s", page)
	}
	list, _, _ := run("--help")
	if strings.Contains(list, "opens a Terminal window") {
		t.Errorf("the command list still says add opens a window:\n%s", list)
	}
}

func TestReq002WindowCommandsNameTheirWindows(t *testing.T) {
	for _, name := range []string{"open", "resume", "close", "update", "restart", "snapshot", "restore", "uninstall"} {
		out, _, _ := run(name, "--help")
		if !strings.Contains(out, "window") {
			t.Errorf("%s page does not name a window:\n%s", name, out)
		}
	}
}

func TestReq003ProjectAddWithHelpRunsNothing(t *testing.T) {
	newProjectEnv(t, "")
	folder := gitRepo(t, t.TempDir(), "demo")
	out, errOut, code := run("project", "add", folder, "--help")
	if code != 0 || errOut != "" || !strings.Contains(out, "Usage:") {
		t.Fatalf("code %d, stderr %q, stdout %q", code, errOut, out)
	}
	store, err := projectStore()
	if err != nil {
		t.Fatal(err)
	}
	list, err := store.List()
	if err != nil || len(list) != 0 {
		t.Errorf("project list after help = %v, %v", list, err)
	}
}

func TestReq003HelpFlagAmongOtherArguments(t *testing.T) {
	ran := recordCommands(t)
	for _, args := range [][]string{
		{"open", "demo", "--name", "x", "--help"},
		{"close", "--all", "-h"},
		{"tui", "--no-motion", "--help"},
	} {
		out, _, code := run(args...)
		if code != 0 || !strings.Contains(out, "Usage:") {
			t.Errorf("%v: code %d, stdout %q", args, code, out)
		}
	}
	if len(*ran) != 0 {
		t.Errorf("a command ran: %v", *ran)
	}
}

func TestReq004UsageErrorPointsToHelp(t *testing.T) {
	_, errOut, code := run("open")
	if code != 2 || !strings.Contains(errOut, "Run 'ccl open --help'") {
		t.Errorf("code %d, stderr %q", code, errOut)
	}
	if strings.Count(errOut, "\n") != 2 {
		t.Errorf("stderr should hold the message and the pointer: %q", errOut)
	}
}

func TestReq004UnknownCommandAndTopic(t *testing.T) {
	for _, args := range [][]string{{"nothing"}, {"help", "nothing"}, {"help", "project", "nothing"}} {
		out, errOut, code := run(args...)
		if code != 2 || out != "" || !strings.Contains(errOut, "Run 'ccl --help'") {
			t.Errorf("%v: code %d, stdout %q, stderr %q", args, code, out, errOut)
		}
	}
}

func TestReq004JSONErrorHasAHint(t *testing.T) {
	_, errOut, code := run("--json", "open")
	var got map[string]string
	if code != 2 || json.Unmarshal([]byte(errOut), &got) != nil || got["hint"] != "Run 'ccl open --help'" {
		t.Errorf("code %d, stderr %q", code, errOut)
	}
}

func TestReq004RuntimeFailureHasNoPointer(t *testing.T) {
	withCommands(t, Command{Name: "boom", Summary: "x", Run: func(*Context, []string) error {
		return errors.New("boom")
	}})
	_, errOut, code := run("boom")
	if code != 1 || strings.Contains(errOut, "Run '") {
		t.Errorf("code %d, stderr %q", code, errOut)
	}
}
