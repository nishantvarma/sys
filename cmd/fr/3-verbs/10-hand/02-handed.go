// handed sends text to the terminal a hand means: the marked pane, else the
// shell of pane (shellOf). In a frame that is p %panel, and where a shell
// waits for Return, o %panel after it, said in one step, for a key cannot wait
// on four scripts. A program that talks runs it. A shell is given it after a
// space, bracketed so that nothing in it runs. Any other program would read
// the text as its keys, and gets none (busy), unless you marked it.
func handed(pane, text string) error {
	dst, eye := "{marked}", false
	marked, _ := tmux("display", "-p", "#{pane_marked_set}")
	if marked != "1" {
		dst, eye = shellOf(pane)
	}
	program, talks := busy(dst)
	switch {
	case talks:
		return typed(dst, text)
	case marked != "1" && program != "":
		return errors.New("no shell at its prompt")
	}
	err := typed(dst, " "+strings.TrimSuffix(text, NL))
	if err == nil && eye {
		_, err = tmux("select-pane", "-t", dst)
	}
	return err
}
