// A terminal in the window is a pty and a screen, st's, as lib/vt keeps it.
// Every program has one: a sentence is seen there, and a view has it behind,
// its console (`doc/design/view.md:/console/`), where the commands that it
// runs write. 7-window draws its rows as strips and hands it keys and mouse.

// start runs what a name stands for (desk.Command), in the desk's folder and
// at the size that it has, or would in the place of the one there. A program
// is told its name in $FR, view/read, but not a terminal, for what you start
// there is no name's; and in $card the address of its group, or where that is
// none the name under the tag, %1: a sign's is the one that shows there, and a
// terminal's its own. In a terminal $WINDOWID is its slot, as in xterm it is
// xterm's window. One that cannot start says why, and has ended.
func (s *host) start(r desk.Run) *program {
	p, under := &program{app: newApp(nil), run: r}, r
	at, size := s.spot(r), desk.Place{W: 80, H: 24}
	if on := s.on(r); at == nil && on != nil {
		at = s.spot(on.run)
		if !desk.Terminal(r.Text) {
			under = on.run
		}
	}
	if at != nil {
		size = at.At
	}
	run, env := desk.Command(r.Text), []string{"card=" +
		cmp.Or(r.Of, "%"+s.desk.Called(under)), "FR=" + r.Path()}
	switch {
	case desk.Terminal(r.Text):
		env = env[:1]
	case tree.Views.MatchString(r.Text):
		name, words, _ := strings.Cut(r.Text, " ")
		run = []string{"rc", "-c", "exec " + name + " -s " + words}
	}
	if !tree.Views.MatchString(r.Text) {
		p.slot = s.newSlot(size)
		env = append(env, fmt.Sprint("WINDOWID=", p.slot))
	}
	c := exec.Command(run[0], run[1:]...)
	c.Dir, c.Env = s.dir, append(slices.Clip(s.env), env...)
	if err := s.open(p, c, size.W, size.H); err != nil {
		p.gone, p.term = true, vt.New(size.W, size.H, io.Discard)
		said := []byte(err.Error())
		go func() { s.events <- news{p: p, out: said} }()
	}
	p.fit(size.W, size.H)
	s.programs = append(s.programs, p)
	return p
}
