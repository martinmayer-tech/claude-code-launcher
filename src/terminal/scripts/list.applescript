-- Lists the open Terminal windows, one line for each.
-- This file is fixed. It takes no argument and holds no caller value.
-- Each line holds the window id, the tab tty, and the tab custom title, separated by tabs.
on run argv
	if (count of argv) is not 0 then error "list.applescript needs 0 arguments" number 2
	set out to ""
	tell application "Terminal"
		repeat with w in windows
			try
				set t to selected tab of w
				set out to out & ((id of w) as text) & tab & (tty of t) & tab & (custom title of t) & linefeed
			end try
		end repeat
	end tell
	return out
end run
