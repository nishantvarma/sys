// newLensing is ol on its arguments but the flag, as its usage says. A lens
// named is fixed, as a desk's view has them (`cmd/ol/README.md`); with none
// named, ol's own Tab turns them. With no thing named ol is on cur, and goes
// where it goes (follow).
func newLensing(args []string) (*lensing, error) {
	win, eye := state.Pane()
	l := &lensing{
		win:   win,
		curf:  state.Path("cur", win),
		prevf: state.Path("prev", win),
		name:  state.Name(),
		last:  -1,
		on:    eye,
	}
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
