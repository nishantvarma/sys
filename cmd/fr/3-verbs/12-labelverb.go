// labelVerb gives a tab a label, which stands after its name on the tab line,
// or with no text takes it off. The tab itself keeps it, in tmux as @label, so
// the two end together. In sys's window the window is asked.
func labelVerb(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: fr label tab [text...]")
	}
	text := strings.Join(strings.Fields(strings.Join(args[1:], " ")), " ")
	if windowed() {
		_, err := ask("label", args[0], text)
		return err
	}
	p, err := paneOf(args[0])
	if err != nil {
		return err
	}
	if err := set("-p", p, "@label", text); err != nil {
		return err
	}
	at, err := fact(p, "#{@frame} #{@slot}")
	if err != nil {
		return err
	}
	id, slot, _ := strings.Cut(at, " ")
	return window{id}.bars(slot)
}
