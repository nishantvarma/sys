// newLensing is ol on its arguments but the flag, as its usage says. A lens
// named is fixed, a tab of the frame's lens view (`doc/design/lens.md`); with
// none named, ol's own Tab turns them. With no thing named ol is on cur, and
// goes where it goes (follow).
func newLensing(args []string) (*lensing, error) {
	win, eye := state.Pane()
	l := &lensing{
		curf:     state.Path("cur", win),
		prevf:    state.Path("prev", win),
		unsavedf: state.Path("unsaved", win),
		textf:    state.Path("text", win),
		slot:     state.Slot(),
		last:     -1,
		on:       eye,
	}
	l.framed = l.slot != ""
	if len(args) > 0 {
		if i := lensNamed(args[0]); i >= 0 {
			l.lens, l.fixed, args = i, true, args[1:]
		}
	}
	var err error
	switch {
	case len(args) == 0:
		l.follows = true
	case len(args) == 1 && !strings.HasPrefix(args[0], "-"):
		l.at, err = wholeOf(args[0])
	default:
		err = errors.New("usage: ol [-p | -s | -v] [lens] [thing]")
	}
	return l, err
}
