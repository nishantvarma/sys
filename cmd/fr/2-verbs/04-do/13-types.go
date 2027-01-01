// types gives a name a text, for p (`sh/p`). Where a program runs that would
// read it as its keys (busy) it says which, and types nothing, but for -y,
// which p says once a person agreed.
func (h *host) types(args []string, from desk.Run) error {
	force := args[0] == "-y"
	if force {
		args = args[1:]
	}
	if len(args) < 2 {
		return errors.New("type what?")
	}
	p, err := h.named(args[0], from)
	switch {
	case err != nil:
		return err
	case p.dead:
		return errors.New(args[0] + " ended")
	case !force && p.busy() != "":
		return fmt.Errorf("%s runs in %s", p.busy(), args[0])
	}
	return p.typed(strings.Join(args[1:], " "))
}
