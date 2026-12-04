// readVerb prints a slot as text, its history then its screen, wrapped
// lines joined: what a program reads back from the shell, or from any
// slot, by name, all a command printed though it scrolled away. In the
// frame of gio's window it is the window's answer (ask), the slot as
// the window draws it, a row a line, a terminal's hist first.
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
