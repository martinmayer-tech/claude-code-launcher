-- Opens a Terminal window that runs a launcher script.
-- This file is fixed. Every value arrives through argv and never enters source.
-- argv: 1 = launcher path, 2 = window title.
-- Returns the window id and the tab tty, separated by a tab character.
on run argv
	if (count of argv) is not 2 then error "open.applescript needs 2 arguments" number 2
	set launcherPath to item 1 of argv
	set windowTitle to item 2 of argv
	set sep to character id 9
	tell application "Terminal"
		activate
		set newTab to do script (quoted form of launcherPath)
		set custom title of newTab to windowTitle
		set newWindow to front window
		return ((id of newWindow) as text) & sep & (tty of newTab)
	end tell
end run
