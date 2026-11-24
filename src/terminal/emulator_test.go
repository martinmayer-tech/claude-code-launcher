package terminal

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
)

// emuRunner stands in for osascript and Terminal. It keeps a list of open
// window ids and answers the two fixed scripts the way Terminal does.
type emuRunner struct {
	mu   sync.Mutex
	next int
	open map[string]bool
}

func newEmuRunner() *emuRunner { return &emuRunner{open: map[string]bool{}} }

func (e *emuRunner) Run(_ context.Context, name string, args ...string) ([]byte, []byte, error) {
	if name != osascriptPath || len(args) == 0 {
		return nil, nil, fmt.Errorf("emulator: unexpected call %q %q", name, args)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	switch filepath.Base(args[0]) {
	case "open.applescript":
		if len(args) != 3 {
			return nil, []byte("open.applescript needs 2 arguments"), errors.New("exit status 1")
		}
		e.next++
		id := strconv.Itoa(e.next + 100)
		e.open[id] = true
		return []byte(id + "\t" + fmt.Sprintf("/dev/ttys%03d", e.next) + "\n"), nil, nil
	case "close.applescript":
		if len(args) != 2 {
			return nil, []byte("close.applescript needs 1 argument"), errors.New("exit status 1")
		}
		if !e.open[args[1]] {
			return nil, []byte("execution error: Can't get window whose id = " + args[1] + ". (-1728)"), errors.New("exit status 1")
		}
		delete(e.open, args[1])
		return nil, nil, nil
	}
	return nil, []byte("unknown script"), errors.New("exit status 1")
}

func TestReq005EmulatorRejectsUnknownCalls(t *testing.T) {
	e := newEmuRunner()
	cases := [][]string{{}, {"/x/other.applescript"}, {"/x/open.applescript", "a"}, {"/x/close.applescript"}}
	for _, args := range cases {
		if _, _, err := e.Run(context.Background(), osascriptPath, args...); err == nil {
			t.Fatalf("args %q: want an error", args)
		}
	}
	if _, _, err := e.Run(context.Background(), "/bin/sh", "x"); err == nil {
		t.Fatal("want an error for another program")
	}
}
