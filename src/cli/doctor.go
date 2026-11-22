package cli

import (
	"fmt"
	"runtime"
	"sort"
)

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
	Detail string `json:"detail"`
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
	for _, n := range names {
		detail, err := checks[n].Run()
		r := checkResult{Name: n, Ok: err == nil, Detail: detail}
		status := "ok  "
		if err != nil {
			r.Detail, failed, status = err.Error(), true, "FAIL"
		}
		results = append(results, r)
		if text != "" {
			text += "\n"
		}
		text += fmt.Sprintf("%s %s: %s", status, r.Name, r.Detail)
	}
	if err := ctx.Print(text, map[string]any{"checks": results}); err != nil {
		return err
	}
	if failed {
		return ErrReported
	}
	return nil
}
