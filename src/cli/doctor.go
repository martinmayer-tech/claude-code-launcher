package cli

import (
	"errors"
	"fmt"
	"runtime"
	"sort"
)

// Check levels. A check that returns no error is ok.
const (
	LevelOK   = "ok"
	LevelWarn = "warn"
	LevelFail = "fail"
)

// CheckError is the error that a check returns to report a level and a fix.
// Any other error counts as a failure with no fix.
type CheckError struct {
	Level string
	Msg   string
	Fix   string
}

func (e *CheckError) Error() string { return e.Msg }

// Warn builds a warning that the doctor shows with its fix.
func Warn(msg, fix string) error { return &CheckError{Level: LevelWarn, Msg: msg, Fix: fix} }

// Fail builds a failure that the doctor shows with its fix.
func Fail(msg, fix string) error { return &CheckError{Level: LevelFail, Msg: msg, Fix: fix} }

// ErrSkipCheck tells the doctor to leave a check out of its report. A check
// returns it when it has nothing to say.
var ErrSkipCheck = errors.New("skip check")

// Check is one doctor check. A check file registers it from init.
type Check struct {
	Name string
	Run  func() (detail string, err error)
}

var checks = map[string]Check{}

// RegisterCheck adds a doctor check. It panics on an empty or duplicate name.
func RegisterCheck(c Check) {
	if c.Name == "" {
		panic("cli: check with an empty name")
	}
	if _, dup := checks[c.Name]; dup {
		panic("cli: duplicate check " + c.Name)
	}
	checks[c.Name] = c
}

var goos = runtime.GOOS

func checkPlatform() (string, error) {
	if goos != "darwin" {
		return "", fmt.Errorf("ccl needs macOS, found %s", goos)
	}
	return goos, nil
}

type checkResult struct {
	Name   string `json:"name"`
	Ok     bool   `json:"ok"`
	Status string `json:"status"`
	Detail string `json:"detail"`
	Fix    string `json:"fix,omitempty"`
}

// grade turns a check's error into its level, detail, and fix.
func grade(detail string, err error) (level, text, fix string) {
	if err == nil {
		return LevelOK, detail, ""
	}
	var ce *CheckError
	if errors.As(err, &ce) {
		return ce.Level, ce.Msg, ce.Fix
	}
	return LevelFail, err.Error(), ""
}

func init() {
	RegisterCheck(Check{Name: "platform", Run: checkPlatform})
	Register(Command{
		Name:    "doctor",
		Summary: "Check that this machine can run ccl",
		Run:     runDoctor,
	})
}

func runDoctor(ctx *Context, _ []string) error {
	names := make([]string, 0, len(checks))
	for n := range checks {
		names = append(names, n)
	}
	sort.Strings(names)
	results := make([]checkResult, 0, len(names))
	failed := false
	text := ""
	labels := map[string]string{LevelOK: "ok  ", LevelWarn: "warn", LevelFail: "FAIL"}
	for _, n := range names {
		detail, err := checks[n].Run()
		if errors.Is(err, ErrSkipCheck) {
			continue
		}
		level, detail, fix := grade(detail, err)
		r := checkResult{Name: n, Ok: level != LevelFail, Status: level, Detail: detail, Fix: fix}
		failed = failed || level == LevelFail
		results = append(results, r)
		if text != "" {
			text += "\n"
		}
		text += fmt.Sprintf("%s %s: %s", labels[level], r.Name, r.Detail)
		if fix != "" {
			text += "\n     fix: " + fix
		}
	}
	if err := ctx.Print(text, map[string]any{"checks": results}); err != nil {
		return err
	}
	if failed {
		return ErrReported
	}
	return nil
}
