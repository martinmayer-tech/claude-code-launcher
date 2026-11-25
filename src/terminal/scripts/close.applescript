-- Closes one Terminal window without a save prompt.
-- This file is fixed. Every value arrives through argv and never enters source.
-- argv: 1 = window id.
-- A window that runs a program asks before it closes, and the question blocks
-- the close. The script first ends the programs on the window's tty with a
-- hangup, the same signal that closing the window sends.
on run argv
	if (count of argv) is not 1 then error "close.applescript needs 1 argument" number 2
	set windowId to (item 1 of argv) as integer
	tell application "Terminal"
		set ttyName to tty of selected tab of (first window whose id is windowId)
	end tell
	if ttyName starts with "/dev/" then
		try
			do shell script "/bin/ps -t " & quoted form of (text 6 thru -1 of ttyName) & " -o pid= | /usr/bin/xargs /bin/kill -HUP"
		end try
		delay 0.3
	end if
	tell application "Terminal"
		close (first window whose id is windowId) saving no
		delay 0.3
		if exists (window id windowId) then error "close.applescript: the window stayed open" number 4
	end tell
end run
