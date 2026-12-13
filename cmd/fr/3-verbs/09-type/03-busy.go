// busy is the program that runs in a pane and would read text as its keys, or
// "" where text may be typed: at a shell's prompt, and to a program that
// talks, one started to be talked to, by t % python3 say (`sh/t`).
func busy(t *tmux, pane string) (program string, talks bool) {
	out, _ := t.run("display", "-p", "-t", pane,
		"#{pane_current_command} #{@talks}")
	program, on, _ := strings.Cut(out, " ")
	sh, _ := t.run("show", "-gv", "default-shell")
	if on == "1" {
		return "", true
	}
	if program == filepath.Base(sh) {
		return "", false
	}
	return program, false
}
