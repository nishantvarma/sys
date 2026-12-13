// readVerb prints a slot as text, history then screen, wrapped lines
// joined, so a program reads back all a command printed. In gio's window
// it prints the window's answer, a row a line, a terminal's history first.
func readVerb(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: studio read slot")
	}
	if windowed() {
		out, err := ask("read", args[0])
		if err != nil {
			return err
		}
		fmt.Println(out)
		return nil
	}
	p, err := paneOf(args[0])
	if err != nil {
		return err
	}
	out, err := (&tmux{}).run("capture-pane", "-p", "-J", "-S", "-",
		"-t", p)
	if err != nil {
		return err
	}
	fmt.Println(out)
	return nil
}
