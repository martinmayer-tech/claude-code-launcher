-- Lists the open Terminal windows, one line for each.
-- This file is fixed. It takes no argument and holds no caller value.
-- Each line holds the window id, the tab tty, and the tab custom title, separated by tab characters.
-- The script reads each property of every window in one Apple event, because
-- one event for each window takes about 3 seconds with 9 windows open.
on run argv
	if (count of argv) is not 0 then error "list.applescript needs 0 arguments" number 2
	set sep to character id 9
	repeat 3 times
		try
			tell application "Terminal"
				set ids to id of every window
				set ttys to tty of selected tab of every window
				set titles to custom title of selected tab of every window
			end tell
			if (count of ids) is (count of ttys) and (count of ids) is (count of titles) then
				set out to ""
				repeat with i from 1 to count of ids
					set out to out & ((item i of ids) as text) & sep & (item i of ttys) & sep & (item i of titles) & linefeed
				end repeat
				return out
			end if
		end try
	end repeat
	error "list.applescript: the windows changed during the read" number 3
end run
