-- Types one line into the selected tab of one Terminal window.
-- This file is fixed. Every value arrives through argv and never enters source.
-- argv: 1 = window id, 2 = the line to type.
on run argv
	if (count of argv) is not 2 then error "send.applescript needs 2 arguments" number 2
	set windowId to (item 1 of argv) as integer
	set lineText to item 2 of argv
	tell application "Terminal"
		do script lineText in (selected tab of (first window whose id is windowId))
	end tell
end run
