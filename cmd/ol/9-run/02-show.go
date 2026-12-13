// show runs ol on its arguments, as its usage says. A lens named is fixed, a
// tab of the frame's lens view (`doc/design/lens`); with none named, ol's own
// Tab turns them. With -s it starts without the eye, as fm -s does, until the
// host's focus key gives it. A typed lens also follows what ed holds unsaved
// (noted), so it draws again as that changes.
func show(args []string) error {
	l := &lensing{last: -1}
	mode, thing := "", ""
	for _, a := range args {
		_, i, named := lensNamed(a)
		switch {
		case a == "-f":
			l.follows = true
		case a == "-w" || a == "-s" || a == "-p":
			mode = a
		case named && !l.fixed:
			l.lens, l.fixed = i, true
		case thing == "" && !strings.HasPrefix(a, "-"):
			thing = a
		default:
			return errors.New("usage: ol [-f] [-w | -s | -p]" +
				" [lens] [thing]")
		}
	}
	win, eye := state.Pane()
	l.curf = state.Path("cur", win)
	l.unsavedf = state.Path("unsaved", win)
	l.textf = state.Path("text", win)
	l.slot = state.Slot()
	l.on, l.framed = eye && mode != "-s", l.slot != ""
	l.at = state.Read(l.curf)
	if l.follows {
		l.said = l.at // heard already, so a thing given stays given
	}
	if thing != "" {
		// a place is absolute, a gone one too; only a word that is
		// a commit or a url, no file with a kind, goes on as it came
		at, err := filepath.Abs(thing)
		if err != nil {
			return err
		}
		l.at = at
		p, _ := outline.Address(thing)
		if _, err := os.Lstat(p); err != nil && kindOf(thing) != "" {
			l.at = thing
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
	switch mode {
	case "-w":
		ui, done, err := outline.Window()
		if err != nil {
			return err
		}
		defer done()
		return l.run(ui, nil, wt)
	case "-s":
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
