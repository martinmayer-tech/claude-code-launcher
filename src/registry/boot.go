package registry

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"time"
)

// BootTimeSource reports the time of the last boot.
type BootTimeSource interface {
	BootTime() (time.Time, error)
}

// bootTimeout limits the run of sysctl.
const bootTimeout = 5 * time.Second

// sysctlBoot reads the kern.boottime value of sysctl.
type sysctlBoot struct{}

func (sysctlBoot) BootTime() (time.Time, error) {
	ctx, cancel := context.WithTimeout(context.Background(), bootTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "sysctl", "-n", "kern.boottime").Output()
	if err != nil {
		return time.Time{}, fmt.Errorf("registry: read boot time: %w", err)
	}
	return parseBootTime(string(out))
}

var bootPattern = regexp.MustCompile(`^\{ sec = (\d+), usec = (\d+) \}`)

// parseBootTime reads a value such as "{ sec = 1, usec = 2 } Thu Jan  1 ...".
func parseBootTime(s string) (time.Time, error) {
	m := bootPattern.FindStringSubmatch(s)
	if m == nil {
		return time.Time{}, fmt.Errorf("registry: invalid boot time %q", s)
	}
	sec, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("registry: invalid boot time: %w", err)
	}
	usec, err := strconv.ParseInt(m[2], 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("registry: invalid boot time: %w", err)
	}
	return time.Unix(sec, usec*int64(time.Microsecond)), nil
}
