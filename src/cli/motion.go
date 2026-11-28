package cli

const motionUsage = "usage: ccl motion [on|off]"

func init() {
	Register(Command{
		Name:    "motion",
		Summary: "Show or set whether the TUI characters animate",
		Run:     runMotion,
	})
}

func runMotion(ctx *Context, args []string) error {
	if len(args) > 1 || (len(args) == 1 && args[0] != "on" && args[0] != "off") {
		return UsageErrorf("%s", motionUsage)
	}
	store, err := projectStore()
	if err != nil {
		return err
	}
	if len(args) == 1 {
		if err := store.SetMotion(args[0] == "on"); err != nil {
			return err
		}
	}
	state := "off"
	if store.Motion() {
		state = "on"
	}
	return ctx.Print("motion "+state, map[string]string{"motion": state})
}
