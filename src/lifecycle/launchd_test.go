package lifecycle

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/iotest"
)

// fakeRunner records each command and answers from a queue or a function.
type fakeRunner struct {
	calls []Cmd
	fn    func(ctx context.Context, c Cmd) (string, error)
}

func (f *fakeRunner) Run(ctx context.Context, c Cmd) (string, error) {
	f.calls = append(f.calls, c)
	if f.fn == nil {
		return "", nil
	}
	return f.fn(ctx, c)
}

func newLauncher(t *testing.T) (*Launcher, *fakeRunner) {
	t.Helper()
	fr := &fakeRunner{}
	return &Launcher{
		Dir:    filepath.Join(t.TempDir(), "ccl"),
		Exe:    "/usr/local/bin/ccl",
		UID:    501,
		Home:   "/Users/tester",
		Path:   "/opt/homebrew/bin:/usr/bin:/bin",
		Runner: fr,
		Now:    fixedNow,
	}, fr
}

func TestReq004StartWritesPlistAndBootstraps(t *testing.T) {
	l, fr := newLauncher(t)
	id, err := l.Start(context.Background(), KindUpdate)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[0-9a-f]{16}$`).MatchString(id) {
		t.Fatalf("id = %q", id)
	}
	plist := filepath.Join(l.Dir, "jobs", id+".plist")
	if len(fr.calls) != 1 {
		t.Fatalf("calls = %v, want one bootstrap", fr.calls)
	}
	c := fr.calls[0]
	if c.Path != "/bin/launchctl" || strings.Join(c.Args, " ") != "bootstrap gui/501 "+plist {
		t.Fatalf("call = %+v", c)
	}
	fi, err := os.Stat(plist)
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("plist stat %v, %v", fi, err)
	}
	for _, d := range []string{"jobs", "logs"} {
		di, err := os.Stat(filepath.Join(l.Dir, d))
		if err != nil || di.Mode().Perm() != 0o700 {
			t.Fatalf("%s stat %v, %v", d, di, err)
		}
	}
	b, _ := os.ReadFile(plist)
	body := string(b)
	for _, want := range []string{
		"com.ccl.job." + id, "<string>/usr/local/bin/ccl</string>", "<string>job-run</string>", "<string>update</string>", "<string>" + id + "</string>",
		"<key>PATH</key>", "<string>/opt/homebrew/bin:/usr/bin:/bin</string>", "<key>HOME</key>", "<string>/Users/tester</string>", "<key>RunAtLoad</key>", filepath.Join(l.Dir, "logs", id+".log"),
	} {
		if !strings.Contains(body, want) {
			t.Errorf("plist lacks %q", want)
		}
	}
}

func TestReq004PlistPassesPlutil(t *testing.T) {
	plutil, err := exec.LookPath("plutil")
	if err != nil {
		t.Skip("plutil is not available on this host")
	}
	l, _ := newLauncher(t)
	id, err := l.Start(context.Background(), KindRestart)
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(plutil, "-lint", filepath.Join(l.Dir, "jobs", id+".plist")).CombinedOutput()
	if err != nil {
		t.Fatalf("plutil -lint: %v: %s", err, out)
	}
}

func TestReq004PlistEscapesStrings(t *testing.T) {
	l, _ := newLauncher(t)
	l.Home = "/Users/a&b<c>"
	id, err := l.Start(context.Background(), KindUpdate)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(l.Dir, "jobs", id+".plist"))
	if strings.Contains(string(b), "a&b<c>") || !strings.Contains(string(b), "a&amp;b&lt;c&gt;") {
		t.Fatalf("plist did not escape the home path: %s", b)
	}
}

func TestReq004OpenJobRefusesBeforeAnyCall(t *testing.T) {
	l, fr := newLauncher(t)
	st := store{dir: l.Dir, now: fixedNow}
	if err := st.save(&File{Phase: PhaseClosed}); err != nil {
		t.Fatal(err)
	}
	_, err := l.Start(context.Background(), KindRestart)
	if !errors.Is(err, ErrJobOpen) {
		t.Fatalf("err = %v, want ErrJobOpen", err)
	}
	if len(fr.calls) != 0 {
		t.Fatalf("calls = %v, want none", fr.calls)
	}
}

func TestReq004DoneJobAllowsStart(t *testing.T) {
	l, _ := newLauncher(t)
	st := store{dir: l.Dir, now: fixedNow}
	if err := st.save(&File{Phase: PhaseDone}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Start(context.Background(), KindRestart); err != nil {
		t.Fatal(err)
	}
}

func TestReq004BootstrapFailureReportsOutput(t *testing.T) {
	l, fr := newLauncher(t)
	fr.fn = func(context.Context, Cmd) (string, error) {
		return "Bootstrap failed: 5: Input/output error", errors.New("exit status 5")
	}
	_, err := l.Start(context.Background(), KindUpdate)
	if err == nil || !strings.Contains(err.Error(), "Input/output error") {
		t.Fatalf("err = %v", err)
	}
}

func TestReq004RejectsBadInput(t *testing.T) {
	l, _ := newLauncher(t)
	l.Exe = "ccl"
	if _, err := l.Start(context.Background(), KindUpdate); err == nil {
		t.Fatal("want an error for a relative executable path")
	}
	l, _ = newLauncher(t)
	if _, err := l.Start(context.Background(), Kind("rm")); err == nil {
		t.Fatal("want an error for an unknown kind")
	}
	l, _ = newLauncher(t)
	l.Rand = iotest.ErrReader(errors.New("no entropy"))
	if _, err := l.Start(context.Background(), KindUpdate); err == nil {
		t.Fatal("want an error when the id source fails")
	}
}

func TestReq004BootoutNamesTheLabel(t *testing.T) {
	fr := &fakeRunner{}
	Bootout(context.Background(), fr, 501, "0123456789abcdef")
	if len(fr.calls) != 1 || strings.Join(fr.calls[0].Args, " ") != "bootout gui/501/com.ccl.job.0123456789abcdef" {
		t.Fatalf("calls = %+v", fr.calls)
	}
	Bootout(context.Background(), fr, 501, "../evil")
	if len(fr.calls) != 1 {
		t.Fatal("a bad id must run no call")
	}
}

func TestReq004ValidID(t *testing.T) {
	if !ValidID("0123456789abcdef") || ValidID("0123456789ABCDEF") || ValidID("short") {
		t.Fatal("ValidID gave a wrong answer")
	}
}
