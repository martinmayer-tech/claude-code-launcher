// Package terminal opens and closes visible Terminal windows that run a
// launcher script. Callers use the Terminal interface. The AppleScript type
// drives real Terminal, and Fake serves tests.
package terminal

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"strconv"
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

// Lister lists the open Terminal windows. AppleScript and Fake implement it.
type Lister interface {
	// List returns each window with its id, tty, and title.
	List(ctx context.Context) ([]Window, error)
}

// Sender types one line into a window. AppleScript and Fake implement it.
type Sender interface {
	// Send types text into the window's tab and presses return.
	Send(ctx context.Context, w Window, text string) error
}

// Focuser brings a window to the front. AppleScript and Fake implement it.
type Focuser interface {
	// Focus raises the window above the others and activates Terminal.
	Focus(ctx context.Context, w Window) error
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

// maxLineLen caps the text of one Send call in characters.
const maxLineLen = 255

// uuidRule matches the version 4 form that NewUUID makes.
var uuidRule = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// titleUUID returns the uuid at the end of a ccl:{name}:{uuid} title.
func titleUUID(title string) (string, bool) {
	i := strings.LastIndex(title, ":")
	if !strings.HasPrefix(title, "ccl:") || i < 0 || !uuidRule.MatchString(title[i+1:]) {
		return "", false
	}
	return title[i+1:], true
}

// checkWindowID requires the canonical text of a non-negative whole number.
func checkWindowID(id string) error {
	if n, err := strconv.Atoi(id); err != nil || n < 0 || strconv.Itoa(n) != id {
		return fmt.Errorf("%w: window id %q is not a number", ErrInvalid, id)
	}
	return nil
}

// validateLine checks the text of a Send call.
func validateLine(text string) error {
	switch {
	case text == "":
		return fmt.Errorf("%w: text is empty", ErrInvalid)
	case len([]rune(text)) > maxLineLen:
		return fmt.Errorf("%w: text is longer than %d characters", ErrInvalid, maxLineLen)
	case strings.IndexFunc(text, unicode.IsControl) >= 0:
		return fmt.Errorf("%w: text holds a control character", ErrInvalid)
	}
	return nil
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
