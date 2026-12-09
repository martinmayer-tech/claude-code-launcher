package cli

const notifyUsage = "usage: ccl notify [on|off]"

func init() {
	Register(Command{
		Name:    "notify",
		Summary: "Show or set whether the TUI sends a notification when a session waits",
		Run:     runNotify,
	})
}

func runNotify(ctx *Context, args []string) error {
	if len(args) > 1 || (len(args) == 1 && args[0] != "on" && args[0] != "off") {
		return UsageErrorf("%s", notifyUsage)
	}
	store, err := projectStore()
	if err != nil {
		return err
	}
	if len(args) == 1 {
		if err := store.SetNotify(args[0] == "on"); err != nil {
			return err
		}
	}
	state := "off"
	if store.Notify() {
		state = "on"
	}
	return ctx.Print("notify "+state, map[string]string{"notify": state})
}
