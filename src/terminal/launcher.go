package terminal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// shellQuote wraps s in single quotes so a shell reads it as one word.
// An inner single quote closes the string, adds an escaped quote, and reopens it.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// ensurePrivateDir creates dir with mode 0700. It refuses an existing folder
// that group or others can reach.
func ensurePrivateDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create launcher folder: %w", err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("check launcher folder: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("launcher folder %s is not a folder", dir)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("%w: launcher folder %s has mode %o, want 0700", ErrInvalid, dir, info.Mode().Perm())
	}
	return nil
}

// launcherPath names the launcher file for one window.
func launcherPath(dir, uuid string) string {
	return filepath.Join(dir, "launcher-"+uuid+".sh")
}

// writeLauncher writes the launcher script with mode 0700 and returns its path.
// The script changes into req.Dir and runs req.Command with exec. Every value
// sits in single quotes, so no value reaches a shell as code.
func writeLauncher(dir, uuid string, req OpenRequest) (string, error) {
	if err := ensurePrivateDir(dir); err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("#!/bin/sh\n")
	b.WriteString("cd -- " + shellQuote(req.Dir) + " || exit 1\n")
	b.WriteString("exec " + shellQuote(req.Command))
	for _, a := range req.Args {
		b.WriteString(" " + shellQuote(a))
	}
	b.WriteString("\n")
	path := launcherPath(dir, uuid)
	if err := os.WriteFile(path, []byte(b.String()), 0o700); err != nil {
		return "", fmt.Errorf("write launcher: %w", err)
	}
	// WriteFile applies the umask, so set the mode again.
	if err := os.Chmod(path, 0o700); err != nil {
		_ = os.Remove(path)
		return "", fmt.Errorf("set launcher mode: %w", err)
	}
	return path, nil
}

// removeLauncher deletes a launcher. A missing file is not an error.
func removeLauncher(path string) error {
	if path == "" {
		return nil
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove launcher: %w", err)
	}
	return nil
}
