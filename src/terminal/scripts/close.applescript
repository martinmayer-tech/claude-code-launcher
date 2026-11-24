-- Closes one Terminal window without a save prompt.
-- This file is fixed. Every value arrives through argv and never enters source.
-- argv: 1 = window id.
on run argv
	if (count of argv) is not 1 then error "close.applescript needs 1 argument" number 2
	set windowId to (item 1 of argv) as integer
	tell application "Terminal"
		close (first window whose id is windowId) saving no
	end tell
end run
