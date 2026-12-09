package terminal

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"sync"
)

// Fake is an in-memory Terminal for tests. It opens no window. It writes a
// real launcher script, so tests can run it.
type Fake struct {
	// Dir is the launcher folder.
	Dir string
	// NewID returns the uuid of a window. It defaults to NewUUID.
	NewID func() string

	// ListErr makes List fail with this error. Tests use it to model a denial.
	ListErr error
	// OnSend runs after Send records a line. Tests use it to model a session that exits.
	OnSend func(w Window, text string)

	mu      sync.Mutex
	next    int
	windows map[string]Window
	sent    []SentLine
	focused []string
}

// SentLine is one line that Send typed.
type SentLine struct {
	WindowID string
	Text     string
}

// Open records a window and writes its launcher.
func (f *Fake) Open(_ context.Context, req OpenRequest) (Window, error) {
	if err := validate(req); err != nil {
		return Window{}, err
	}
	newID := f.NewID
	if newID == nil {
		newID = NewUUID
	}
	uuid := newID()
	launcher, err := writeLauncher(f.Dir, uuid, req)
	if err != nil {
		return Window{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next++
	w := Window{
		ID:       strconv.Itoa(f.next),
		TTY:      fmt.Sprintf("/dev/ttys%03d", f.next),
		Title:    Title(req.Name, uuid),
		Launcher: launcher,
	}
	if f.windows == nil {
		f.windows = map[string]Window{}
	}
	f.windows[w.ID] = w
	return w, nil
}

// Close forgets the window and removes its launcher.
func (f *Fake) Close(_ context.Context, w Window) error {
	f.mu.Lock()
	known, ok := f.windows[w.ID]
	delete(f.windows, w.ID)
	f.mu.Unlock()
	if !ok {
		return fmt.Errorf("%w: window %s", ErrWindowNotFound, w.ID)
	}
	return removeLauncher(known.Launcher)
}

// Windows lists the open windows, ordered by id.
func (f *Fake) Windows() []Window {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]Window, 0, len(f.windows))
	for _, w := range f.windows {
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool {
		a, _ := strconv.Atoi(out[i].ID)
		b, _ := strconv.Atoi(out[j].ID)
		return a < b
	})
	return out
}

// List returns the open windows, or ListErr.
func (f *Fake) List(context.Context) ([]Window, error) {
	if f.ListErr != nil {
		return nil, f.ListErr
	}
	return f.Windows(), nil
}

// Send records the line for an open window and then runs OnSend.
func (f *Fake) Send(_ context.Context, w Window, text string) error {
	if err := validateLine(text); err != nil {
		return err
	}
	f.mu.Lock()
	known, ok := f.windows[w.ID]
	if ok {
		f.sent = append(f.sent, SentLine{WindowID: w.ID, Text: text})
	}
	f.mu.Unlock()
	if !ok {
		return fmt.Errorf("%w: window %s", ErrWindowNotFound, w.ID)
	}
	if f.OnSend != nil {
		f.OnSend(known, text)
	}
	return nil
}

// Sent returns the lines that Send typed, in order.
func (f *Fake) Sent() []SentLine {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]SentLine(nil), f.sent...)
}

// Focus records the id of an open window.
func (f *Fake) Focus(_ context.Context, w Window) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.windows[w.ID]; !ok {
		return fmt.Errorf("%w: window %s", ErrWindowNotFound, w.ID)
	}
	f.focused = append(f.focused, w.ID)
	return nil
}

// Focused returns the ids that Focus recorded, in order.
func (f *Fake) Focused() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.focused...)
}
