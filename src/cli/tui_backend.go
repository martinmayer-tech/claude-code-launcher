package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/projects"
	"github.com/martinmayer-tech/claude-code-launcher/src/resume"
	"github.com/martinmayer-tech/claude-code-launcher/src/sessions"
	"github.com/martinmayer-tech/claude-code-launcher/src/tui"
)

var errNoTerminal = errors.New("ccl tui needs a terminal for input and output")

// tuiBackend implements tui.Backend over the packages that the commands use.
// Each call builds fresh handles through the same constructors as the
// commands, so the TUI holds no state.
type tuiBackend struct{}

func (tuiBackend) Projects() ([]tui.Project, error) {
	store, err := projectStore()
	if err != nil {
		return nil, err
	}
	list, err := store.List()
	if err != nil {
		return nil, err
	}
	out := make([]tui.Project, len(list))
	for i, p := range list {
		out[i] = tui.Project{Name: p.Name, Path: p.Path, RemoteControl: p.RemoteControl}
	}
	return out, nil
}

// Sessions reconciles the registry and adds the external sessions of the
// project folders. It prunes no launcher, because the refresh calls it every
// 2 seconds.
func (tuiBackend) Sessions() ([]tui.Session, error) {
	reg, err := newLister()
	if err != nil {
		return nil, err
	}
	entries, err := reg.Reconcile()
	if err != nil {
		return nil, err
	}
	out := make([]tui.Session, len(entries))
	for i, e := range entries {
		out[i] = tui.Session{Name: e.Name, Repo: e.RepoPath, Status: string(e.Status), RemoteControl: e.RemoteControl, WaitingSince: waitingSince(e.Status, e.UpdatedAt), EndedAtRestart: e.EndedAtRestart}
	}
	for _, x := range externalSessions(reg) {
		out = append(out, tui.Session{Name: externalName(x.PID), Repo: x.CWD, Status: string(x.Status), External: true, PID: x.PID, WaitingSince: waitingSince(x.Status, x.StatusUpdatedAt)})
	}
	return out, nil
}

func (tuiBackend) PastSessions(project string) ([]tui.PastSession, error) {
	repo, err := resolveRepo(project)
	if err != nil {
		return nil, err
	}
	found, err := resume.ListSessions(resumeRoot(), repo)
	if err != nil {
		return nil, err
	}
	out := make([]tui.PastSession, len(found))
	for i, s := range found {
		out[i] = tui.PastSession{ID: s.ID, Title: s.Title, LastActive: s.LastActive}
	}
	return out, nil
}

func (tuiBackend) Open(project string) (string, error) {
	p, err := projectByName(project)
	if err != nil {
		return "", err
	}
	o, err := newOpener()
	if err != nil {
		return "", err
	}
	res, err := o.Open(context.Background(), sessions.Request{Repo: p.Path, RemoteControl: p.RemoteControl})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Opened session %s. Answer the folder trust prompt in the window if it shows.", res.Name), nil
}

func (tuiBackend) Resume(project, id string) (string, error) {
	repo, err := resolveRepo(project)
	if err != nil {
		return "", err
	}
	found, err := resume.ListSessions(resumeRoot(), repo)
	if err != nil {
		return "", err
	}
	session, err := resume.FindSession(found, id)
	if err != nil {
		return "", err
	}
	r, err := newResumer()
	if err != nil {
		return "", err
	}
	res, err := r.Resume(context.Background(), resume.Request{Repo: repo, Session: session, RemoteControl: remoteControlFor(repo)})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Resumed session %s as %s", res.SessionID, res.Name), nil
}

func (tuiBackend) Close(name string) (string, error) {
	c, err := newCloser()
	if err != nil {
		return "", err
	}
	res, err := c.Close(context.Background(), name)
	if err != nil {
		return "", err
	}
	if err := clearRestartFlag(c, res.Name); err != nil {
		return "", err
	}
	pruneAfterClose(c)
	return closedText(res), nil
}

// Focus brings the window of a live session to the front. It reads only the
// registry entry and never reconciles.
func (tuiBackend) Focus(name string) (string, error) {
	f, err := newFocuser()
	if err != nil {
		return "", err
	}
	return f.Focus(context.Background(), name)
}

func (tuiBackend) Snapshot() (string, error) {
	job, err := newJob()
	if err != nil {
		return "", err
	}
	rep, err := job.Snapshot(context.Background())
	if err != nil {
		return "", err
	}
	text := "no running sessions"
	if len(rep.Sessions) > 0 {
		text = oneLine(sessionLines(rep)) + ". Press R to reopen them."
	}
	if rep.Count(lifecycle.StateCloseFailed) > 0 {
		return "", errors.New(oneLine(sessionLines(rep)))
	}
	return text, nil
}

func (tuiBackend) Restore() (string, error) {
	rep, ended, err := restoreSessions(context.Background())
	if err != nil {
		return "", err
	}
	if len(ended) > 0 {
		text, failed := endedResult(ended)
		if failed {
			return "", errors.New(oneLine(text))
		}
		return oneLine(text), nil
	}
	if rep.Idle {
		return "No job is waiting.", nil
	}
	text := fmt.Sprintf("The job reads %s.", rep.Phase)
	if len(rep.Sessions) > 0 {
		text = oneLine(sessionLines(rep)) + ". " + text
	}
	if rep.Phase != lifecycle.PhaseDone {
		return "", errors.New(text)
	}
	return text, nil
}

// oneLine joins the lines of s so the status line shows them on one row.
func oneLine(s string) string { return strings.ReplaceAll(s, "\n", "; ") }

// DefaultName is the name that ccl project add gives the folder at path. It
// is empty for the file system root, which has no name.
func (tuiBackend) DefaultName(path string) (string, error) {
	home, err := projectHome()
	if err != nil {
		return "", err
	}
	folder, err := absPath(path, home)
	if err != nil {
		return "", err
	}
	if filepath.Dir(folder) == folder {
		return "", nil
	}
	return defaultProjectName(folder, home)
}

// AddProject checks trust and saves the project, as ccl project add does. It
// opens no window. A folder that Claude Code does not trust returns an error
// that wraps tui.ErrNotTrusted, so the TUI can offer the trust window.
func (tuiBackend) AddProject(path, name string) (string, error) {
	name, folder, err := addProject(path, name)
	if errors.Is(err, projects.ErrNotTrusted) {
		return "", fmt.Errorf("%w: %w", tui.ErrNotTrusted, err)
	}
	if err != nil {
		return "", err
	}
	return addedText(name, folder), nil
}

// AddProjectAfterTrust opens Claude Code in the folder, waits for the trust
// flag, and saves the project.
func (tuiBackend) AddProjectAfterTrust(path, name string) (string, error) {
	home, name, folder, err := resolveAdd(path, name)
	if err != nil {
		return "", err
	}
	if err := openAndWaitForTrust(home, folder); err != nil {
		return "", err
	}
	name, folder, err = saveProject(name, folder)
	if err != nil {
		return "", err
	}
	return addedText(name, folder), nil
}

// RemoveProject deletes the project entry. It leaves the folder and every
// session alone.
func (tuiBackend) RemoveProject(name string) (string, error) {
	store, err := projectStore()
	if err != nil {
		return "", err
	}
	if err := store.Remove(name); err != nil {
		return "", err
	}
	return "Removed project " + name + ". The folder is untouched and its sessions keep running.", nil
}

// RenameProject renames a project in place, as ccl project rename does.
func (tuiBackend) RenameProject(oldName, newName string) (string, error) {
	return renameProject(oldName, newName)
}

// SetRemoteControl writes the Remote Control setting of a project.
func (tuiBackend) SetRemoteControl(name string, on bool) (string, error) {
	store, err := projectStore()
	if err != nil {
		return "", err
	}
	if err := store.SetRemoteControl(name, on); err != nil {
		return "", err
	}
	return fmt.Sprintf("Project %s: remote-control %s. The next open or resume uses it.", name, onOff(on)), nil
}

// Update starts the update job, as ccl update does, and returns at once. The
// job closes every session, upgrades Claude Code, and reopens the sessions.
func (tuiBackend) Update() (string, error) {
	l, err := newLauncher()
	if err != nil {
		return "", err
	}
	id, err := l.Start(context.Background(), lifecycle.KindUpdate)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Started update job %s. Every session closes and reopens.", id), nil
}

// UpdateStatus reads update.json. A job counts only when it started at or
// after since, so the file of an earlier job never ends the wait.
func (tuiBackend) UpdateStatus(since time.Time) (tui.UpdateState, error) {
	l, err := newLauncher()
	if err != nil {
		return tui.UpdateState{}, err
	}
	st, ok, err := lifecycle.ReadStatus(l.Dir)
	if err != nil {
		return tui.UpdateState{}, err
	}
	if !ok || st.State != lifecycle.StatusDone || st.StartedAt.Before(since) {
		return tui.UpdateState{}, nil
	}
	detail := oneLine(st.Detail)
	switch st.Outcome {
	case lifecycle.OutcomeFailed, lifecycle.OutcomeTimeout, lifecycle.OutcomeNotInstalled:
		return tui.UpdateState{Done: true, Failed: true, Text: strings.TrimSpace(fmt.Sprintf("update %s. %s", st.Outcome, detail))}, nil
	case lifecycle.OutcomeUpgraded:
		return tui.UpdateState{Done: true, Text: strings.TrimSpace(fmt.Sprintf("Claude Code upgraded from %s to %s. %s", st.VersionBefore, st.VersionAfter, detail))}, nil
	}
	return tui.UpdateState{Done: true, Text: strings.TrimSpace(fmt.Sprintf("Claude Code is %s. %s", st.Outcome, detail))}, nil
}
