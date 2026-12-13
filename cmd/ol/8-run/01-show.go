// show runs ol on its arguments, as its usage says. A lens named is fixed, a
// tab of the frame's lens view (`doc/design/lens.md`); with none named, ol's
// own Tab turns them. With -s it starts without the eye, as fm -s does, until
// the host's focus key gives it. A typed lens also follows what ed holds
// unsaved (noted), so it draws again as that changes.
func show(args []string) error {
	l := &lensing{last: -1}
	mode, thing := "", ""
	for _, a := range args {
		_, i, named := lensNamed(a)
		switch {
		case a == "-s" || a == "-p" || a == "-v":
			mode = a
		case named && !l.fixed:
			l.lens, l.fixed = i, true
		case thing == "" && !strings.HasPrefix(a, "-"):
			thing = a
		default:
			return errors.New("usage: ol [-s | -p | -v] [lens] " +
				"[thing]")
		}
	}
	if mode == "-v" {
		outline.Verbs(os.Stdout, l.verbs())
		return nil
	}
	win, eye := state.Pane()
	l.curf = state.Path("cur", win)
	l.prevf = state.Path("prev", win)
	l.unsavedf = state.Path("unsaved", win)
	l.textf = state.Path("text", win)
	l.slot = state.Slot()
	l.on, l.framed = eye && mode != "-s", l.slot != ""
	l.at = state.Read(l.curf)
	l.follows = thing == "" && mode != "-p"
	if thing != "" {
		// a place is absolute, one not there too; a word that is no
		// file here but has a kind is a commit, a url or a pronoun
		at, err := filepath.Abs(thing)
		if err != nil {
			return err
		}
		l.at = at
		p, _ := outline.Address(thing)
		if _, err := os.Lstat(p); err != nil {
			switch kindOf(thing) {
			case "":
			case "commit":
				l.at = thing
				if lenses[l.lens].name != "inspect" {
					l.at = addressed(thing)
				}
			case "url":
				l.at = thing
			default: // a pronoun, gone say
				l.at = addressed(thing)
			}
		}
	}
	if mode == "-p" {
		return l.print(os.Stdout)
	}
	var follows []string
	if l.follows {
		follows = append(follows, l.curf)
	}
	if !l.fixed || lenses[l.lens].typed {
		follows = append(follows, l.unsavedf, l.textf)
	}
	var dirs []string
	for _, p := range follows {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		dirs = append(dirs, filepath.Dir(p))
	}
	wt, err := watch.New(dirs...)
	if err != nil {
		return err
	}
	if mode == "-s" {
		return l.run(outline.Stream(os.Stdin, os.Stdout), nil, wt)
	}
	t, err := tty.New()
	if err != nil {
		return err
	}
	t.Write(tty.AltOn + tty.Civis)
	t.Flush()
	t.Focus()
	t.Mouse()
	t.Paste()
	defer func() {
		t.Write(tty.PasteOff + tty.MouseOff + tty.FocusOff +
			tty.AltOff + tty.Cnorm)
		t.Flush()
		t.Close()
	}()
	home, _ := os.UserHomeDir()
	return l.run(view.New(t, home), t, wt)
}
