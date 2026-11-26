package hub

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
)

const (
	// maxStarts is the most starts that fall inside one backoff window.
	maxStarts = 3
	// backoffWindow is the span in which maxStarts applies.
	backoffWindow = 10 * time.Minute
)

// Hub is the hub that the supervisor checks. *Starter fits.
type Hub interface {
	Running() (bool, error)
	Start(ctx context.Context) (Result, error)
}

// Action names what one Ensure call did.
type Action string

// The four actions.
const (
	ActionRunning Action = "running"
	ActionStarted Action = "started"
	ActionSkipped Action = "skipped"
	// ActionStopped means the supervisor opened nothing because it stopped.
	ActionStopped Action = "stopped"
)

// EnsureResult describes one Ensure call.
type EnsureResult struct {
	Action Action
	// Reason explains a skip or a stop.
	Reason    string
	SessionID string
	WindowID  string
	TTY       string
}

// Supervisor reopens a missing hub, within the backoff limit.
type Supervisor struct {
	Hub Hub
	// Dir is the folder that holds hub-health.json.
	Dir string
	// Lock takes the lifecycle lock. It returns lifecycle.ErrLocked while a
	// live process holds it.
	Lock func() (release func(), err error)
	// JobOpen reports whether a lifecycle job is open.
	JobOpen func() (bool, error)
	// Now is the clock. It defaults to time.Now.
	Now func() time.Time
}

// Ensure checks the hub once. It takes the lifecycle lock first, and it skips
// while a job holds the lock or stays open. It opens a missing hub unless
// maxStarts starts already fall inside the backoff window. In that case it
// writes the stopped state and opens nothing. The stopped state holds until
// ClearStopped runs, whatever the clock says.
func (s *Supervisor) Ensure(ctx context.Context) (EnsureResult, error) {
	release, err := s.Lock()
	if errors.Is(err, lifecycle.ErrLocked) {
		return EnsureResult{Action: ActionSkipped, Reason: "update job running"}, nil
	}
	if err != nil {
		return EnsureResult{}, err
	}
	defer release()
	open, err := s.JobOpen()
	if err != nil {
		return EnsureResult{}, err
	}
	if open {
		return EnsureResult{Action: ActionSkipped, Reason: "a job is open"}, nil
	}
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	t := now()
	h := readHealth(s.Dir)
	h.Starts = recent(h.Starts, t, backoffWindow)
	running, err := s.Hub.Running()
	if err != nil {
		return EnsureResult{}, err
	}
	if running {
		h.State, h.Detail = StateOK, ""
		return EnsureResult{Action: ActionRunning}, writeHealth(s.Dir, &h, t)
	}
	if h.State == StateStopped {
		return EnsureResult{Action: ActionStopped, Reason: h.Detail}, nil
	}
	if len(h.Starts) >= maxStarts {
		h.State, h.Detail = StateStopped, stoppedDetail
		if err := writeHealth(s.Dir, &h, t); err != nil {
			return EnsureResult{}, err
		}
		return EnsureResult{Action: ActionStopped, Reason: stoppedDetail}, nil
	}
	h.Starts = append(h.Starts, t.UTC())
	h.State, h.Detail = StateOK, ""
	if err := writeHealth(s.Dir, &h, t); err != nil {
		return EnsureResult{}, fmt.Errorf("record the start: %w", err)
	}
	res, err := s.Hub.Start(ctx)
	if err != nil {
		return EnsureResult{}, err
	}
	out := EnsureResult{Action: ActionStarted, SessionID: res.SessionID, WindowID: res.Window.ID, TTY: res.Window.TTY}
	if res.AlreadyRunning {
		out.Action = ActionRunning
	}
	return out, nil
}
