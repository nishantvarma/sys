// typeVerb pastes text into a tab by name, for p (`sh/p`). Where a program
// runs that would read it as keys (busy) it says which and types nothing, but
// for -y, which p says once a person agreed. In sys's window the window is
// asked.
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
	if run, talks := busy(p); run != "" && !talks && verb == "type" {
		return fmt.Errorf("%s runs in %s", run, args[0])
	}
	return typed(p, text)
}
