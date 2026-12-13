// handed pastes text, after a space, in the marked pane, else in the shell
// of pane (shellOf), and only while that shell waits at its prompt, for a
// program there would read the text as keys. The paste is bracketed, so
// nothing in it runs.
func handed(pane, text string) error {
	t := &tmux{}
	dst, eye := "{marked}", false
	if set, _ := t.run("display", "-p", "#{pane_marked_set}"); set != "1" {
		dst, eye = shellOf(t, pane)
		sh, _ := t.run("show", "-gv", "default-shell")
		at, _ := t.run("display", "-p", "-t", dst,
			"#{pane_current_command}")
		if at != filepath.Base(sh) {
			return errors.New("no shell at its prompt")
		}
	}
	for _, c := range [][]string{
		{"copy-mode", "-q", "-t", dst},
		{"set-buffer", "-b", "p", "--", " " + text},
		{"paste-buffer", "-d", "-p", "-b", "p", "-t", dst},
	} {
		if _, err := t.run(c...); err != nil {
			return err
		}
	}
	if eye {
		t.run("select-pane", "-t", dst)
	}
	return nil
}
