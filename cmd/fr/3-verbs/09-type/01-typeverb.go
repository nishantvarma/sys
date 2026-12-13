// typeVerb pastes text into a tab by name, for p (`sh/p`). Where a program
// runs that would read it as keys (busy) it says which and types nothing, but
// for -y, which p says once a person agreed. A line's end that the text closes
// on is Return, and with none nothing runs. The paste is bracketed, so a shell
// takes any other as text; -- lets text start with -. In gio's window the
// window is asked.
func typeVerb(args []string) error {
	verb := "type"
	if len(args) > 0 && args[0] == "-y" {
		verb, args = "force", args[1:]
	}
	if len(args) < 2 {
		return errors.New("usage: fr type [-y] tab text...")
	}
	text := strings.Join(args[1:], " ")
	if windowed() {
		_, err := ask(verb, args[0], text)
		return err
	}
	p, err := paneOf(args[0])
	if err != nil {
		return err
	}
	t := &tmux{}
	if run, _ := busy(t, p); run != "" && verb == "type" {
		return fmt.Errorf("%s runs in %s", run, args[0])
	}
	return typed(t, p, text)
}
