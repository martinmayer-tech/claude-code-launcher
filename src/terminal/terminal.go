// Package terminal opens and closes visible Terminal windows that run a
// launcher script. Callers use the Terminal interface. The AppleScript type
// drives real Terminal, and Fake serves tests.
package terminal

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// Errors that callers test with errors.Is.
var (
	// ErrInvalid marks a request that the adapter refuses before any file or call.
	ErrInvalid = errors.New("invalid request")
	// ErrTimeout marks a call that outlived its timeout.
	ErrTimeout = errors.New("terminal call timed out")
	// ErrPermission marks a missing Automation grant (AppleScript error -1743).
	ErrPermission = errors.New("terminal automation permission denied")
	// ErrWindowNotFound marks a window that no longer exists.
	ErrWindowNotFound = errors.New("terminal window not found")
)

// maxNameLen caps the window name in characters.
const maxNameLen = 255

// OpenRequest describes one window to open.
type OpenRequest struct {
	// Name is the window name. It becomes part of the title.
	Name string
	// Dir is the working folder that the launcher changes into.
	Dir string
	// Command is the program that the launcher runs with exec.
	Command string
	// Args are the arguments of Command. Each reaches it as one argument.
	Args []string
}

// Window identifies an open Terminal window.
type Window struct {
	// ID is the Terminal window id.
	ID string
	// TTY is the device path of the window's tab.
	TTY string
	// Title is the custom title, ccl:{name}:{uuid}.
	Title string
	// Launcher is the path of the launcher script that the window runs.
	Launcher string
}

// Terminal opens and closes windows.
type Terminal interface {
	// Open writes a launcher script and opens a window that runs it.
	Open(ctx context.Context, req OpenRequest) (Window, error)
	// Close closes the window and removes its launcher script.
	Close(ctx context.Context, w Window) error
}

// Title builds the window title ccl:{name}:{uuid}.
func Title(name, uuid string) string {
	return "ccl:" + name + ":" + uuid
}

// NewUUID returns a random version 4 UUID.
func NewUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("terminal: no random source: " + err.Error())
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// validate checks a request before any file is written.
func validate(req OpenRequest) error {
	switch {
	case req.Name == "":
		return fmt.Errorf("%w: name is empty", ErrInvalid)
	case len([]rune(req.Name)) > maxNameLen:
		return fmt.Errorf("%w: name is longer than %d characters", ErrInvalid, maxNameLen)
	case strings.IndexFunc(req.Name, unicode.IsControl) >= 0:
		return fmt.Errorf("%w: name holds a control character", ErrInvalid)
	case req.Dir == "":
		return fmt.Errorf("%w: working folder is empty", ErrInvalid)
	case req.Command == "":
		return fmt.Errorf("%w: command is empty", ErrInvalid)
	}
	for _, v := range append([]string{req.Dir, req.Command}, req.Args...) {
		if strings.ContainsRune(v, 0) {
			return fmt.Errorf("%w: a value holds a NUL byte", ErrInvalid)
		}
	}
	return nil
}
