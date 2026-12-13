package tui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	// RefreshInterval is how often the model reloads the session list.
	RefreshInterval = 2 * time.Second
	// AnimInterval is the time between frames while a character animates.
	AnimInterval = 400 * time.Millisecond
	// BlinkInterval is the time between the idle bursts of the running sessions.
	// Each burst plays one idle action on every running row.
	BlinkInterval = 8 * time.Second
)

type focus int

const (
	focusProjects focus = iota
	focusSessions
	focusPast
)

// scheduleTick is a variable so tests can swap the timer.
var scheduleTick = func(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return tickMsg{} })
}

// scheduleAnim and scheduleBlink are variables so tests can count the timers.
var (
	scheduleAnim = func(d time.Duration) tea.Cmd {
		return tea.Tick(d, func(time.Time) tea.Msg { return animMsg{} })
	}
	scheduleBlink = func(d time.Duration) tea.Cmd {
		return tea.Tick(d, func(time.Time) tea.Msg { return blinkMsg{} })
	}
)

type (
	tickMsg   struct{}
	animMsg   struct{}
	blinkMsg  struct{}
	loadedMsg struct {
		projects []Project
		sessions []Session
		err      error
	}
	sessionsMsg struct {
		sessions []Session
		err      error
	}
	// notifiedMsg ends a notification. A failure carries its error.
	notifiedMsg struct{ err error }
	pastMsg     struct {
		project string
		items   []PastSession
		err     error
	}
	updateStartedMsg struct {
		text string
		err  error
	}
	updateStateMsg struct {
		state UpdateState
		err   error
	}
	// projectResultMsg ends a project action. A success reloads both lists and
	// moves the cursor to the project that selectName names.
	projectResultMsg struct {
		text       string
		err        error
		selectName string
		// offer is set when an add failed because Claude Code does not trust
		// the folder. It holds what a second enter needs.
		offer *trustOffer
	}
	// pasteReadMsg carries the clipboard text that ctrl+v read.
	pasteReadMsg struct {
		text string
		err  error
	}
	resultMsg struct {
		text string
		err  error
		// closed names the session that a successful close ended.
		closed string
	}
)

// Model is the Bubble Tea model of the TUI. It holds no data of its own beyond
// the last lists that the backend returned.
type Model struct {
	backend Backend
	keys    keyMap
	help    help.Model
	// theme holds the styles of the palette variant.
	theme theme
	// now is the clock that the waiting badge reads.
	now func() time.Time
	// version is the release version that the header shows.
	version string

	projects []Project
	sessions []Session
	past     []PastSession
	// git holds the last git read, keyed by project folder.
	git map[string]GitState

	focus         focus
	projectCursor int
	sessionCursor int
	pastCursor    int
	pastProject   string

	// confirmClose holds the session name while a close awaits its second press.
	confirmClose string
	// confirmForget holds the session name while a clear awaits its second x.
	confirmForget string
	// confirmRemove holds the project name while a remove awaits its y.
	confirmRemove string
	// trust holds the add that awaits a second enter to open Claude Code.
	trust *trustOffer
	// prompt is the open text prompt, and input is its text field.
	prompt promptKind
	input  field
	// promptNote is a line shown above the open prompt, such as why it
	// offers no default name.
	promptNote string
	// addPath holds the folder while the name prompt of an add is open.
	addPath string
	// renameFrom holds the project name while the rename prompt is open.
	renameFrom string
	// filter narrows the project list by name.
	filter string
	// showHelp is true while the full help view is open.
	showHelp bool
	// selectName names the project that the next load puts the cursor on.
	selectName string
	status     string
	width      int
	// height is the window height, or 0 before the first size message.
	height   int
	quitting bool
	// loaded turns true after the first load ends, so the first frame
	// shows loading and not an empty state.
	loaded bool

	// motion lets characters animate. With it off, no animation timer runs.
	motion bool
	// frame counts the animation ticks.
	frame int
	// beat counts the blink timer firings. It picks each row's idle action.
	beat int
	// burst counts the animation ticks that the current burst still plays.
	burst int
	// trans holds the status transition that each session row still plays.
	trans map[string]transition
	// last holds the status of each session at the last refresh.
	last map[string]string
	// animOn and blinkOn are true while that timer is in flight.
	animOn, blinkOn bool
	// opening names the project whose open call is running.
	opening string
	// storing is 1 while a snapshot runs and 2 while a restore runs.
	storing int
	// confirmUpdate is true while an update awaits its second press.
	confirmUpdate bool
	// updating is true from the confirmed key until the job ends.
	updating bool
	// updateSince is when the confirmed key was pressed.
	updateSince time.Time
	// hatch counts the animation ticks that the chick still shows.
	hatch int
	// sel is the text that a mouse drag selects.
	sel selection
	// waves holds the sessions whose bye wave still plays.
	waves map[string]wave
}

// wave is one bye wave on a closed session's row.
type wave struct {
	left    int
	session Session
}

// Option changes how New builds the model.
type Option func(*Model)

// WithMotion lets the characters animate. Without it the model shows static
// faces and starts no animation timer.
func WithMotion(on bool) Option {
	return func(m *Model) { m.motion = on }
}

// WithVersion sets the version that the header shows.
func WithVersion(v string) Option {
	return func(m *Model) { m.version = v }
}

// WithClock sets the clock that the waiting badge reads. The default is
// time.Now.
func WithClock(now func() time.Time) Option {
	return func(m *Model) { m.now = now }
}

// WithPlain turns plain mode on or off. In plain mode the screen holds no
// colour code. New turns it on when NO_COLOR is set.
func WithPlain(on bool) Option {
	return func(m *Model) { m.theme = newTheme(m.theme.dark, on) }
}

// New builds the model around a backend.
func New(b Backend, opts ...Option) Model {
	m := Model{backend: b, keys: newKeyMap(), now: time.Now, theme: newTheme(true, os.Getenv("NO_COLOR") != "")}
	for _, o := range opts {
		o(&m)
	}
	m.help = newHelp(m.theme)
	return m
}

// newHelp builds the footer. Key names take the accent colour and labels the
// muted colour. The colours are fixed numbers, because the default help
// styles use adaptive colours, which make the renderer query the terminal.
func newHelp(th theme) help.Model {
	h := help.New()
	key := lipgloss.NewStyle().Foreground(accent.colour(th.dark))
	h.ShortSeparator = "  "
	h.Styles = help.Styles{
		Ellipsis:       th.dim,
		ShortKey:       key,
		ShortDesc:      th.dim,
		ShortSeparator: th.dim,
		FullKey:        key,
		FullDesc:       th.dim,
		FullSeparator:  th.dim,
	}
	return h
}

// Init loads both lists and starts the refresh and git timers.
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.loadFirst(), scheduleTick(RefreshInterval), scheduleGit(GitInterval), tea.RequestBackgroundColor)
}

// loadFirst drops the old exited sessions, then loads both lists. Only Init
// calls it, so a refresh tick drops nothing. A failed drop never stops the load.
func (m Model) loadFirst() tea.Cmd {
	b := m.backend
	load := m.loadAll()
	return func() tea.Msg {
		_ = b.DropOld()
		return load()
	}
}

func (m Model) loadAll() tea.Cmd {
	b := m.backend
	return func() tea.Msg {
		var msg loadedMsg
		msg.projects, msg.err = b.Projects()
		if msg.err != nil {
			return msg
		}
		msg.sessions, msg.err = b.Sessions()
		return msg
	}
}

func (m Model) loadSessions() tea.Cmd {
	b := m.backend
	return func() tea.Msg {
		s, err := b.Sessions()
		return sessionsMsg{sessions: s, err: err}
	}
}

func (m Model) act(f func() (string, error)) tea.Cmd {
	return func() tea.Msg {
		text, err := f()
		return resultMsg{text: text, err: err}
	}
}

// Update handles one message, then starts any timer that a character needs.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	return next.(Model).withTimers(cmd)
}

// withTimers starts the animation timer while a character animates and the
// blink timer while a session runs. It starts neither with motion off.
func (m Model) withTimers(cmd tea.Cmd) (tea.Model, tea.Cmd) {
	if !m.motion || m.quitting {
		return m, cmd
	}
	cmds := []tea.Cmd{cmd}
	if !m.animOn && m.animating() {
		m.animOn = true
		cmds = append(cmds, scheduleAnim(AnimInterval))
	}
	if !m.blinkOn && m.hasStatus("running") {
		m.blinkOn = true
		cmds = append(cmds, scheduleBlink(BlinkInterval))
	}
	return m, tea.Batch(cmds...)
}

// animating reports whether any character moves.
func (m Model) animating() bool {
	return m.burst > 0 || len(m.trans) > 0 || m.opening != "" || m.storing != 0 || len(m.waves) > 0 ||
		m.updating || m.hatch > 0 ||
		m.hasStatus("waiting") || m.hasStatus("window-lost") || m.hasStatus("unknown")
}

func (m Model) hasStatus(status string) bool {
	for _, s := range m.sessions {
		if s.Status == status {
			return true
		}
	}
	return false
}

// onAnim advances every character by one frame and ages the waves.
func (m Model) onAnim() Model {
	m.animOn = false
	if !m.motion {
		return m
	}
	m.frame++
	m.burst = max(0, m.burst-1)
	m.trans = m.agedTransitions()
	waves := make(map[string]wave, len(m.waves))
	for name, w := range m.waves {
		if w.left--; w.left > 0 {
			waves[name] = w
		}
	}
	m.waves = waves
	m.hatch = max(0, m.hatch-1)
	return m
}

func (m Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case animMsg:
		return m.onAnim(), nil
	case blinkMsg:
		m.blinkOn = false
		if m.motion && m.hasStatus("running") {
			m.beat++
			m.burst = burstTicks
		}
		return m, nil
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.SetWidth(msg.Width)
	case tea.BackgroundColorMsg:
		m.theme = newTheme(msg.IsDark(), m.theme.plain)
		m.help = newHelp(m.theme)
		m.help.SetWidth(m.width)
	case tea.PasteMsg:
		return m.pasteText(msg.Content), nil
	case pasteReadMsg:
		if msg.err != nil {
			m.status = "error: " + msg.err.Error()
			return m, nil
		}
		return m.pasteText(msg.text), nil
	case tea.MouseClickMsg:
		return m.onPress(msg.Mouse()), nil
	case tea.MouseMotionMsg:
		return m.onDrag(msg.Mouse()), nil
	case tea.MouseReleaseMsg:
		return m.onRelease(msg.Mouse())
	case copiedMsg:
		return m.onCopied(msg), nil
	case tea.MouseWheelMsg:
		return m.onWheel(msg.Mouse()), nil
	case projectResultMsg:
		if msg.offer != nil {
			m.trust = msg.offer
			m.status = msg.offer.path + " is not trusted by Claude Code. Press enter to open Claude Code there and wait. Any other key cancels."
			return m, nil
		}
		if msg.err != nil {
			m.status = "error: " + msg.err.Error()
			return m, nil
		}
		m.status, m.selectName = msg.text, msg.selectName
		return m, m.loadAll()
	case tickMsg:
		if m.quitting {
			return m, nil
		}
		cmds := []tea.Cmd{m.loadSessions(), scheduleTick(RefreshInterval)}
		if m.updating {
			cmds = append(cmds, m.pollUpdate())
		}
		return m, tea.Batch(cmds...)
	case gitTickMsg:
		if m.quitting {
			return m, nil
		}
		return m, tea.Batch(m.readGit(), scheduleGit(GitInterval))
	case gitMsg:
		m.git = msg.states
	case updateStartedMsg:
		if msg.err != nil {
			m.updating = false
			m.status = "error: " + msg.err.Error()
			return m, nil
		}
		m.status = msg.text
	case updateStateMsg:
		return m.onUpdateState(msg), nil
	case loadedMsg:
		first := !m.loaded
		m.loaded = true
		if msg.err != nil {
			m.status = "error: " + msg.err.Error()
			return m, nil
		}
		m.projects = msg.projects
		m.selectProject()
		if first {
			m.offerReopen(msg.sessions)
		}
		notify := m.notifyCmd(m.setSessions(msg.sessions))
		return m, tea.Batch(notify, m.readGit())
	case sessionsMsg:
		if msg.err != nil {
			m.status = "error: " + msg.err.Error()
			return m, nil
		}
		return m, m.notifyCmd(m.setSessions(msg.sessions))
	case notifiedMsg:
		if msg.err != nil {
			m.status = "error: " + msg.err.Error()
		}
	case pastMsg:
		if msg.err != nil {
			m.status = "error: " + msg.err.Error()
			return m, nil
		}
		m.past, m.pastProject, m.pastCursor, m.focus = msg.items, msg.project, 0, focusPast
		m.status = ""
	case resultMsg:
		m.opening, m.storing = "", 0
		if msg.err != nil {
			m.status = "error: " + msg.err.Error()
		} else {
			m.status = msg.text
			m.startWave(msg.closed)
		}
		return m, m.loadSessions()
	case tea.KeyPressMsg:
		return m.onKey(msg)
	}
	return m, nil
}

// offerReopen names the sessions that a restart ended on the status line.
func (m *Model) offerReopen(sessions []Session) {
	n := 0
	for _, s := range sessions {
		if s.EndedAtRestart {
			n++
		}
	}
	switch {
	case n == 1:
		m.status = "1 session ended at the last restart. Press R to reopen it."
	case n > 1:
		m.status = fmt.Sprintf("%d sessions ended at the last restart. Press R to reopen them.", n)
	}
}

// startWave plays the bye wave for a session that a close just ended.
func (m *Model) startWave(name string) {
	if !m.motion || name == "" {
		return
	}
	waves := make(map[string]wave, len(m.waves)+1)
	for k, v := range m.waves {
		waves[k] = v
	}
	for _, s := range m.sessions {
		if s.Name == name {
			waves[name] = wave{left: waveTicks, session: s}
		}
	}
	m.waves = waves
}

// setSessions takes a new session list and returns the sessions that just
// changed to waiting.
func (m *Model) setSessions(s []Session) []Session {
	changed := m.startedWaiting(s)
	m.noteStatuses(s)
	m.sessions = s
	list, _ := m.visibleSessions()
	m.sessionCursor = clamp(m.sessionCursor, len(list))
	return changed
}

// startedWaiting lists the sessions that wait now and held another status at
// the last refresh. The first load and a session that stays waiting add none.
func (m Model) startedWaiting(next []Session) []Session {
	var out []Session
	for _, s := range next {
		if prev, known := m.last[s.Name]; known && prev != "waiting" && s.Status == "waiting" {
			out = append(out, s)
		}
	}
	return out
}

// notifyCmd sends one notification for each session that started to wait. It
// sends none when the setting is off. A failed send ends the run of the
// command and returns its error for the status line.
func (m Model) notifyCmd(started []Session) tea.Cmd {
	if len(started) == 0 {
		return nil
	}
	b := m.backend
	texts := make([]string, len(started))
	for i, s := range started {
		texts[i] = m.waitText(s)
	}
	return func() tea.Msg {
		if !b.NotifyEnabled() {
			return nil
		}
		for _, text := range texts {
			if err := b.Notify("ccl", text); err != nil {
				return notifiedMsg{err: err}
			}
		}
		return nil
	}
}

// waitText is the text of the notification for a waiting session.
func (m Model) waitText(s Session) string {
	for _, p := range m.projects {
		if p.Path == s.Repo {
			return fmt.Sprintf("Session %s in project %s waits for you", s.Name, p.Name)
		}
	}
	return fmt.Sprintf("Session %s waits for you", s.Name)
}

// selectProject keeps the project cursor on the list. It moves the cursor to
// the project that selectName names, once.
func (m *Model) selectProject() {
	list := m.visibleProjects()
	if m.selectName != "" {
		for i, p := range list {
			if p.Name == m.selectName {
				m.projectCursor = i
			}
		}
		m.selectName = ""
	}
	m.projectCursor = clamp(m.projectCursor, len(list))
}

func clamp(i, n int) int {
	if i >= n {
		i = n - 1
	}
	if i < 0 {
		i = 0
	}
	return i
}

func (m Model) onKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.sel = selection{}
	if msg.String() == "ctrl+c" {
		m.quitting = true
		return m, tea.Quit
	}
	if m.prompt != promptNone {
		return m.onPromptKey(msg)
	}
	if key.Matches(msg, m.keys.Quit) {
		m.quitting = true
		return m, tea.Quit
	}
	if m.showHelp {
		if key.Matches(msg, m.keys.Help, m.keys.Back) {
			m.showHelp = false
		}
		return m, nil
	}
	if m.confirmRemove != "" {
		name := m.confirmRemove
		m.confirmRemove = ""
		if msg.String() == "y" {
			b := m.backend
			return m, m.projectAct(func() (string, error) { return b.RemoveProject(name) }, "")
		}
		m.status = "remove cancelled"
		return m, nil
	}
	if m.trust != nil {
		offer := *m.trust
		m.trust = nil
		if key.Matches(msg, m.keys.Enter) {
			b := m.backend
			m.status = "Waiting up to 2 minutes for you to accept the trust prompt in " + offer.path
			return m, m.projectAct(func() (string, error) { return b.AddProjectAfterTrust(offer.path, offer.name) }, offer.name)
		}
		m.status = "add cancelled"
		return m, nil
	}
	if m.confirmForget != "" {
		name := m.confirmForget
		m.confirmForget = ""
		if key.Matches(msg, m.keys.Forget) {
			return m, m.act(func() (string, error) { return m.backend.Forget(name) })
		}
		m.status = "remove cancelled"
		return m, nil
	}
	if m.confirmClose != "" {
		name := m.confirmClose
		m.confirmClose = ""
		if key.Matches(msg, m.keys.Close) {
			b := m.backend
			return m, func() tea.Msg {
				text, err := b.Close(name)
				return resultMsg{text: text, err: err, closed: name}
			}
		}
		m.status = "close cancelled"
		return m, nil
	}
	if m.confirmUpdate {
		m.confirmUpdate = false
		if key.Matches(msg, m.keys.Update) {
			return m.startUpdate()
		}
		m.status = "update cancelled"
		return m, nil
	}
	if m.focus == focusPast {
		return m.onPastKey(msg)
	}
	switch {
	case key.Matches(msg, m.keys.Move):
		m.move(msg.String())
	case key.Matches(msg, m.keys.Tab):
		if m.focus == focusProjects {
			m.focus = focusSessions
		} else {
			m.focus = focusProjects
		}
	case key.Matches(msg, m.keys.Help):
		m.showHelp = true
	case key.Matches(msg, m.keys.Back):
		m.filter = ""
		m.selectProject()
	case key.Matches(msg, m.keys.Filter):
		m.startPrompt(promptFilter, m.filter)
	case key.Matches(msg, m.keys.Add):
		m.startPrompt(promptPath, "")
	case key.Matches(msg, m.keys.Remove):
		return m.onRemoveKey()
	case key.Matches(msg, m.keys.Rename):
		return m.onRenameKey()
	case key.Matches(msg, m.keys.Remote):
		return m.onRemoteKey()
	case key.Matches(msg, m.keys.Enter):
		if m.focus == focusSessions {
			return m.onFocusKey()
		}
		return m.onProjectKey(func(b Backend, p Project) (string, error) { return b.Open(p.Name) })
	case key.Matches(msg, m.keys.Open):
		return m.onProjectKey(func(b Backend, p Project) (string, error) { return b.Open(p.Name) })
	case key.Matches(msg, m.keys.Resume):
		return m.onResumeKey()
	case key.Matches(msg, m.keys.Close):
		list, _ := m.visibleSessions()
		if len(list) == 0 {
			m.status = "no session to close"
			return m, nil
		}
		if m.refuseExternal("close") {
			return m, nil
		}
		name := list[m.sessionCursor].Name
		m.confirmClose = name
		m.status = fmt.Sprintf("close %s? press c again to confirm, any other key cancels", name)
	case key.Matches(msg, m.keys.Forget):
		return m.onForgetKey()
	case key.Matches(msg, m.keys.Update):
		if m.updating {
			m.status = "an update is running"
			return m, nil
		}
		m.confirmUpdate = true
		m.status = "update Claude Code? every session closes and reopens. press u again to confirm, any other key cancels"
	case key.Matches(msg, m.keys.Snapshot):
		b := m.backend
		m.storing = 1
		return m, m.act(b.Snapshot)
	case key.Matches(msg, m.keys.Restore):
		if m.storing == 2 {
			return m, nil
		}
		b := m.backend
		m.storing = 2
		return m, m.act(b.Restore)
	}
	return m, nil
}

// startUpdate calls the backend once and leaves Piyo to the status line.
func (m Model) startUpdate() (tea.Model, tea.Cmd) {
	b := m.backend
	m.updating, m.updateSince, m.hatch = true, time.Now(), 0
	m.status = "starting the update"
	return m, func() tea.Msg {
		text, err := b.Update()
		return updateStartedMsg{text: text, err: err}
	}
}

func (m Model) pollUpdate() tea.Cmd {
	b, since := m.backend, m.updateSince
	return func() tea.Msg {
		s, err := b.UpdateStatus(since)
		return updateStateMsg{state: s, err: err}
	}
}

// onUpdateState ends the update when the job has finished. The chick shows
// only for a job that succeeded, and only with motion on.
func (m Model) onUpdateState(msg updateStateMsg) Model {
	if msg.err != nil {
		m.updating = false
		m.status = "error: " + msg.err.Error()
		return m
	}
	if !msg.state.Done {
		return m
	}
	m.updating = false
	if msg.state.Failed {
		m.status = "error: " + msg.state.Text
		return m
	}
	m.status = msg.state.Text
	if m.motion {
		m.hatch = hatchTicks
	}
	return m
}

func (m Model) onProjectKey(f func(Backend, Project) (string, error)) (tea.Model, tea.Cmd) {
	p, ok := m.current()
	if !ok {
		m.status = noProject
		return m, nil
	}
	b := m.backend
	m.opening = p.Name
	return m, m.act(func() (string, error) { return f(b, p) })
}

// onFocusKey brings a live session forward. An ended session gets a hint
// and no backend call.
func (m Model) onFocusKey() (tea.Model, tea.Cmd) {
	list, _ := m.visibleSessions()
	if len(list) == 0 {
		m.status = "no session selected"
		return m, nil
	}
	s := list[clamp(m.sessionCursor, len(list))]
	if s.Status != "running" && s.Status != "waiting" {
		m.status = fmt.Sprintf("%s is %s. Press r to resume it", s.Name, s.Status)
		return m, nil
	}
	b, name := m.backend, s.Name
	if s.External {
		pid := s.PID
		return m, m.act(func() (string, error) { return b.FocusExternal(pid) })
	}
	return m, m.act(func() (string, error) { return b.Focus(name) })
}

// refuseExternal reports whether the session under the cursor is external. If
// so it sets the status line to a refusal of the verb. ccl never closes,
// removes, or resumes a session that it did not open.
func (m *Model) refuseExternal(verb string) bool {
	if m.focus != focusSessions {
		return false
	}
	list, _ := m.visibleSessions()
	if len(list) == 0 {
		return false
	}
	s := list[clamp(m.sessionCursor, len(list))]
	if !s.External {
		return false
	}
	m.status = fmt.Sprintf("%s is a session ccl did not open. ccl cannot %s it", s.Name, verb)
	return true
}

// onForgetKey asks to remove the selected session. Only an exited session may
// go, and it goes on a second press of the key.
func (m Model) onForgetKey() (tea.Model, tea.Cmd) {
	if m.focus != focusSessions {
		return m, nil
	}
	list, _ := m.visibleSessions()
	if len(list) == 0 {
		m.status = "no session to remove"
		return m, nil
	}
	s := list[clamp(m.sessionCursor, len(list))]
	if m.refuseExternal("remove") {
		return m, nil
	}
	if s.Status != "exited" {
		m.status = fmt.Sprintf("%s is %s. Only an exited session can be removed", s.Name, s.Status)
		return m, nil
	}
	m.confirmForget = s.Name
	m.status = fmt.Sprintf("remove %s? press x again to confirm, any other key cancels", s.Name)
	return m, nil
}

func (m Model) onResumeKey() (tea.Model, tea.Cmd) {
	if m.refuseExternal("resume") {
		return m, nil
	}
	p, ok := m.current()
	if !ok {
		m.status = noProject
		return m, nil
	}
	b, name := m.backend, p.Name
	return m, func() tea.Msg {
		items, err := b.PastSessions(name)
		return pastMsg{project: name, items: items, err: err}
	}
}

func (m Model) onPastKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.focus = focusProjects
	case "up", "k":
		m.pastCursor = clamp(m.pastCursor-1, len(m.past))
	case "down", "j":
		m.pastCursor = clamp(m.pastCursor+1, len(m.past))
	case "enter":
		if len(m.past) == 0 {
			return m, nil
		}
		b, project, id := m.backend, m.pastProject, m.past[m.pastCursor].ID
		m.focus = focusProjects
		m.status = "resuming " + id + ". This waits up to 10 seconds."
		return m, m.act(func() (string, error) { return b.Resume(project, id) })
	}
	return m, nil
}

func (m *Model) move(k string) {
	d := 1
	if k == "up" || k == "k" {
		d = -1
	}
	if m.focus == focusSessions {
		list, _ := m.visibleSessions()
		m.sessionCursor = clamp(m.sessionCursor+d, len(list))
		return
	}
	m.moveProject(d)
}

// noProject is the status text of a project key with no project under the
// cursor.
const noProject = "no project selected. Press a to add one"

// moveProject moves the project cursor and resets the session cursor, because
// the right pane then shows another project.
func (m *Model) moveProject(d int) {
	next := clamp(m.projectCursor+d, len(m.visibleProjects()))
	if next != m.projectCursor {
		m.sessionCursor = 0
	}
	m.projectCursor = next
}

// current returns the project under the cursor of the filtered list.
func (m Model) current() (Project, bool) {
	list := m.visibleProjects()
	if len(list) == 0 {
		return Project{}, false
	}
	return list[clamp(m.projectCursor, len(list))], true
}

// visibleProjects is the project list that the filter leaves.
func (m Model) visibleProjects() []Project {
	if m.filter == "" {
		return m.projects
	}
	want := strings.ToLower(m.filter)
	var out []Project
	for _, p := range m.projects {
		if strings.Contains(strings.ToLower(p.Name), want) {
			out = append(out, p)
		}
	}
	return out
}

// visibleSessions lists the sessions of the selected project, then the
// sessions that match no project. The count is how many belong to the project.
func (m Model) visibleSessions() ([]Session, int) {
	var own, other []Session
	p, ok := m.current()
	for _, s := range m.sessions {
		switch {
		case ok && s.Repo == p.Path:
			own = append(own, s)
		case !m.isProjectFolder(s.Repo):
			other = append(other, s)
		}
	}
	return append(own, other...), len(own)
}

// isProjectFolder reports whether any project, filtered out or not, has this
// folder.
func (m Model) isProjectFolder(path string) bool {
	for _, p := range m.projects {
		if p.Path == path {
			return true
		}
	}
	return false
}

// sessionCount is the number of sessions in the folder of a project.
func (m Model) sessionCount(p Project) int {
	n := 0
	for _, s := range m.sessions {
		if s.Repo == p.Path {
			n++
		}
	}
	return n
}

// waitingCount is the number of waiting sessions in the folder of a project.
func (m Model) waitingCount(p Project) int {
	n := 0
	for _, s := range m.sessions {
		if s.Repo == p.Path && s.Status == "waiting" {
			n++
		}
	}
	return n
}

// waitingTotal is the number of waiting sessions in all.
func (m Model) waitingTotal() int {
	n := 0
	for _, s := range m.sessions {
		if s.Status == "waiting" {
			n++
		}
	}
	return n
}

// noteStatuses starts a transition for each session whose status changed since
// the last refresh. The first refresh, an unchanged status, and motion off
// start none.
func (m *Model) noteStatuses(next []Session) {
	last := make(map[string]string, len(next))
	var trans map[string]transition
	for _, s := range next {
		last[s.Name] = s.Status
		prev, known := m.last[s.Name]
		if !m.motion || !known || prev == s.Status {
			continue
		}
		if tr, ok := newTransition(prev, s.Status); ok {
			if trans == nil {
				trans = make(map[string]transition, len(m.trans)+1)
				for k, v := range m.trans {
					trans[k] = v
				}
			}
			trans[s.Name] = tr
		}
	}
	m.last = last
	if trans != nil {
		m.trans = trans
	}
}

// agedTransitions moves each transition one tick on and drops the finished ones.
func (m Model) agedTransitions() map[string]transition {
	if len(m.trans) == 0 {
		return nil
	}
	out := make(map[string]transition, len(m.trans))
	for name, tr := range m.trans {
		if tr.left--; tr.left > 0 {
			out[name] = tr
		}
	}
	return out
}
