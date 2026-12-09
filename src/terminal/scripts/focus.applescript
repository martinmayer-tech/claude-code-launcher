-- Brings one Terminal window to the front and activates Terminal.
-- This file is fixed. Every value arrives through argv and never enters source.
-- argv: 1 = window id.
-- A window that no longer exists makes the script fail, so osascript exits non-zero.
on run argv
	if (count of argv) is not 1 then error "focus.applescript needs 1 argument" number 2
	set windowId to (item 1 of argv) as integer
	tell application "Terminal"
		set index of (first window whose id is windowId) to 1
		activate
	end tell
end run
