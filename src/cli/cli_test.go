package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
)

// run executes the CLI and returns stdout, stderr, and the exit code.
func run(args ...string) (string, string, int) {
	var out, errOut bytes.Buffer
	code := Run(args, &out, &errOut)
	return out.String(), errOut.String(), code
}

// withCommands swaps the registry for the test and restores it after.
func withCommands(t *testing.T, cmds ...Command) {
	t.Helper()
	saved := commands
	commands = map[string]Command{}
	t.Cleanup(func() { commands = saved })
	for _, c := range cmds {
		Register(c)
	}
}

func TestReq001VersionJSON(t *testing.T) {
	for _, args := range [][]string{{"--version", "--json"}, {"--json", "--version"}} {
		out, errOut, code := run(args...)
		if code != 0 || errOut != "" {
			t.Fatalf("%v: code %d, stderr %q", args, code, errOut)
		}
		var got map[string]string
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("%v: stdout %q is not JSON: %v", args, out, err)
		}
		if got["version"] != Version {
			t.Fatalf("version %q, want %q", got["version"], Version)
		}
	}
}

func TestReq001VersionText(t *testing.T) {
	out, _, code := run("--version")
	if code != 0 || out != "ccl "+Version+"\n" {
		t.Fatalf("code %d, stdout %q", code, out)
	}
}

func TestReq002RegisterRejectsBadNames(t *testing.T) {
	withCommands(t, Command{Name: "dup", Summary: "x", Run: nil})
	for _, name := range []string{"", "dup"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("Register(%q) did not panic", name)
				}
			}()
			Register(Command{Name: name})
		}()
	}
}

func TestReq002HelpListsSortedCommands(t *testing.T) {
	noop := func(*Context, []string) error { return nil }
	withCommands(t,
		Command{Name: "zeta", Summary: "last one", Run: noop},
		Command{Name: "alpha", Summary: "first one", Run: noop})
	for _, args := range [][]string{{"--help"}, {"-h"}, {"help"}, {}} {
		out, _, code := run(args...)
		if code != 0 {
			t.Fatalf("%v: code %d", args, code)
		}
		a, z := strings.Index(out, "alpha"), strings.Index(out, "zeta")
		if a < 0 || z < 0 || a > z || !strings.Contains(out, "first one") {
			t.Fatalf("%v: help output %q", args, out)
		}
	}
}

func TestReq002HelpJSON(t *testing.T) {
	withCommands(t, Command{Name: "alpha", Summary: "first one", Run: func(*Context, []string) error { return nil }})
	out, _, code := run("--help", "--json")
	var got struct {
		Commands []struct{ Name, Summary string }
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 {
		t.Fatalf("code %d, stdout %q, err %v", code, out, err)
	}
	if len(got.Commands) != 1 || got.Commands[0].Name != "alpha" {
		t.Fatalf("commands %+v", got.Commands)
	}
}

func TestReq002UnknownCommand(t *testing.T) {
	withCommands(t)
	_, errOut, code := run("nope")
	if code != 2 || !strings.Contains(errOut, "nope") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

func TestReq002UnknownCommandJSON(t *testing.T) {
	withCommands(t)
	out, errOut, code := run("nope", "--json")
	var got map[string]string
	if err := json.Unmarshal([]byte(errOut), &got); err != nil {
		t.Fatalf("stderr %q is not JSON: %v", errOut, err)
	}
	if code != 2 || out != "" || got["error"] == "" {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
	}
}

func TestReq002DispatchPassesContext(t *testing.T) {
	var gotArgs []string
	var gotJSON bool
	withCommands(t, Command{Name: "echo", Summary: "x", Run: func(ctx *Context, args []string) error {
		gotArgs, gotJSON = args, ctx.JSON
		return ctx.Print("hello", map[string]string{"say": "hello"})
	}})
	out, _, code := run("echo", "a", "b")
	if code != 0 || out != "hello\n" || strings.Join(gotArgs, ",") != "a,b" || gotJSON {
		t.Fatalf("code %d, out %q, args %v, json %v", code, out, gotArgs, gotJSON)
	}
	out, _, _ = run("echo", "--json")
	if out != "{\"say\":\"hello\"}\n" || !gotJSON {
		t.Fatalf("json out %q, json %v", out, gotJSON)
	}
}

func TestReq002CommandErrors(t *testing.T) {
	cases := []struct {
		err  error
		code int
		msg  string
	}{
		{errors.New("boom"), 1, "boom"},
		{UsageErrorf("bad flag %s", "-x"), 2, "bad flag -x"},
		{ErrReported, 1, ""},
	}
	for _, c := range cases {
		withCommands(t, Command{Name: "fail", Summary: "x", Run: func(*Context, []string) error { return c.err }})
		_, errOut, code := run("fail")
		if code != c.code || !strings.Contains(errOut, c.msg) {
			t.Fatalf("%v: code %d, stderr %q", c.err, code, errOut)
		}
		if errors.Is(c.err, ErrReported) && errOut != "" {
			t.Fatalf("ErrReported printed %q", errOut)
		}
	}
}

// Tests never run the real launcher prune, which would call osascript.
func init() { pruneLaunchers = func([]registry.Entry) {} }
