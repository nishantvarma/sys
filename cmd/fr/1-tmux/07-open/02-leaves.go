// leaves is what a desk's session does as the desk's window leaves it.
const leaves = `if -F '#{==:#{hook_window},%[1]s}' {
	run-shell 'cd ~/.local/state/sys &&
		rm -f desk/%[1]s shown/%[1]s unseen/%[1]s'
	kill-session -t =%[2]s
}`
