// handed sends text to the terminal a hand means: the marked pane, else the
// shell of pane (shellOf). In a frame that is p %panel, and where a shell
// waits for Return, o %panel after it, said in one step, for a key cannot wait
// on four scripts. A program that talks runs it. A shell is given it after a
// space, bracketed so that nothing in it runs. Any other program would read
// the text as its keys, and gets none (busy).
func handed(pane, text string) error {
	t := &tmux{}
	dst, eye := "{marked}", false
	set, _ := t.run("display", "-p", "#{pane_marked_set}")
	if set != "1" {
		dst, eye = shellOf(t, pane)
	}
	program, talks := busy(t, dst)
	switch {
	case talks:
		return typed(t, dst, text)
	case set != "1" && program != "":
		return errors.New("no shell at its prompt")
	}
	err := typed(t, dst, " "+strings.TrimSuffix(text, "\n"))
	if err == nil && eye {
		_, err = t.run("select-pane", "-t", dst)
	}
	return err
}
