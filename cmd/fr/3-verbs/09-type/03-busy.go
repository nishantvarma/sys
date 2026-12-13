// busy is the program that runs in a pane, "" at a shell's prompt, and whether
// it talks: it was started to be talked to, by t % python3 say (`sh/t`). Any
// other would read text as its keys.
func busy(pane string) (program string, talks bool) {
	out, _ := fact(pane, "#{pane_current_command} #{@talks}")
	program, on, _ := strings.Cut(out, " ")
	if on != "1" && program == shell() {
		return "", false
	}
	return program, on == "1"
}
