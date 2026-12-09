package cli

import (
	"fmt"
	"os/exec"
)

// notifyBinary is the fixed path of osascript.
const notifyBinary = "/usr/bin/osascript"

// notifyScript is the fixed AppleScript for a notification. It holds no value
// from the caller. The title and the text reach it through argv.
var notifyScript = []string{
	"on run argv",
	"display notification (item 2 of argv) with title (item 1 of argv)",
	"end run",
}

// notifyRun is a variable so tests can swap the process run.
var notifyRun = func(bin string, args []string) error {
	out, err := exec.Command(bin, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, oneLine(string(out)))
	}
	return nil
}

// NotifyEnabled reads the notify setting on each call, so ccl notify off in
// another terminal takes effect at once. A store that can't be read leaves
// notifications on.
func (tuiBackend) NotifyEnabled() bool {
	store, err := projectStore()
	return err != nil || store.Notify()
}

// Notify shows one macOS notification. The double dash ends the option list,
// so a text that starts with a dash stays an argument.
func (tuiBackend) Notify(title, text string) error {
	args := make([]string, 0, 2*len(notifyScript)+3)
	for _, line := range notifyScript {
		args = append(args, "-e", line)
	}
	args = append(args, "--", title, text)
	if err := notifyRun(notifyBinary, args); err != nil {
		return fmt.Errorf("notification: %w", err)
	}
	return nil
}
