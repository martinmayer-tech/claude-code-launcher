// Package install copies and signs the ccl binary at a fixed path, sets up
// the hub folder and the launch agent, removes them again, and probes the
// Terminal Automation grant from three contexts.
package install

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/martinmayer-tech/claude-code-launcher/src/hub"
	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
)

const codesign = "/usr/bin/codesign"

// Errors that callers test with errors.Is.
var (
	// ErrJobOpen marks a refusal while an update or restart job is open.
	ErrJobOpen = errors.New("an update or restart job is open")
	// ErrBadIdentity marks a signing identity that fails the pattern.
	ErrBadIdentity = errors.New("the signing identity holds characters that are not allowed")
)

// adHoc is the codesign identity that names no certificate.
const adHoc = "-"

var identityRule = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._()@:-]{0,127}$`)

// BinaryPath returns the fixed path of the installed binary under home.
func BinaryPath(home string) string { return filepath.Join(home, ".local", "bin", "ccl") }

// AgentManager installs and removes the hub supervisor agent. *hub.Agent fits it.
type AgentManager interface {
	Install(ctx context.Context) error
	Remove(ctx context.Context) error
	PlistPath() string
}

// Installer places the binary, the hub folder, and the launch agent.
type Installer struct {
	// Home is the user's home folder.
	Home string
	// DataDir is the ccl data folder.
	DataDir string
	// Exe is the absolute path of the running binary to copy.
	Exe string
	// SignID is the codesign identity. An empty value signs ad hoc.
	SignID string
	Runner lifecycle.Runner
	Agent  AgentManager
	// JobOpen reports an open update or restart job.
	JobOpen func() (bool, error)
	// HubInstall writes the hub folder. It defaults to hub.Install.
	HubInstall func(dir string) error
}

// InstallResult lists what Install placed.
type InstallResult struct {
	Binary   string `json:"binary"`
	Identity string `json:"identity"`
	HubDir   string `json:"hubDir"`
	Agent    string `json:"agent"`
}

func (i *Installer) identity() (string, error) {
	if i.SignID == "" {
		return adHoc, nil
	}
	if !identityRule.MatchString(i.SignID) {
		return "", ErrBadIdentity
	}
	return i.SignID, nil
}

func (i *Installer) refuseOpenJob() error {
	open, err := i.JobOpen()
	if err != nil {
		return err
	}
	if open {
		return ErrJobOpen
	}
	return nil
}

// Install checks the identity and the job state, copies and signs the binary,
// writes the hub folder, and loads the supervisor agent. It runs twice safely.
func (i *Installer) Install(ctx context.Context) (InstallResult, error) {
	id, err := i.identity()
	if err != nil {
		return InstallResult{}, err
	}
	if err := i.refuseOpenJob(); err != nil {
		return InstallResult{}, err
	}
	if !filepath.IsAbs(i.Exe) {
		return InstallResult{}, fmt.Errorf("install: the source binary needs an absolute path, got %q", i.Exe)
	}
	bin := BinaryPath(i.Home)
	if err := copyBinary(i.Exe, bin); err != nil {
		return InstallResult{}, err
	}
	if out, err := i.Runner.Run(ctx, lifecycle.Cmd{Path: codesign, Args: []string{"--force", "--sign", id, bin}}); err != nil {
		_ = os.Remove(bin)
		return InstallResult{}, fmt.Errorf("install: codesign failed: %w: %s", err, strings.TrimSpace(out))
	}
	hubDir := filepath.Join(i.DataDir, "hub")
	hubInstall := i.HubInstall
	if hubInstall == nil {
		hubInstall = hub.Install
	}
	if err := hubInstall(hubDir); err != nil {
		return InstallResult{}, err
	}
	if err := i.Agent.Install(ctx); err != nil {
		return InstallResult{}, err
	}
	return InstallResult{Binary: bin, Identity: id, HubDir: hubDir, Agent: i.Agent.PlistPath()}, nil
}

// copyBinary copies src to dst through a temp file and a rename, with mode 0755.
func copyBinary(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("install: %w", err)
	}
	defer in.Close()
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // a bin folder is a shared 0755 folder
		return err
	}
	tmp, err := os.CreateTemp(dir, ".ccl-install-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, cerr := io.Copy(tmp, in)
	err = errors.Join(cerr, tmp.Close(), os.Chmod(name, 0o755)) //nolint:gosec // an executable needs 0755
	if err == nil {
		err = os.Rename(name, dst)
	}
	if err != nil {
		_ = os.Remove(name)
		return fmt.Errorf("install: %w", err)
	}
	return nil
}
