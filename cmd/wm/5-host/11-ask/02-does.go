// does does what fr asks of the window (state.Asked), by its word, and returns
// the answer, or an error that says why not. The text is read first, so a word
// is always of the desk as it is now, and while it cannot be read none is
// done, but under a window manager (load). A word said in a terminal is of
// that, by whatever name it is called now. One said from nowhere, of no name,
// is of none, but read and -, for they lose nothing, are of the tab with the
// eye.
func (s *host) does(a *state.Asked) (said string, err error) {
	if s.follow(); s.wrong != nil && s.held == nil {
		return "", s.wrong
	}
	from, name := desk.From(a.From, a.Card), strings.Join(a.Args, " ")
	if p := s.leads(a.Session); p != nil && desk.Terminal(p.run.Text) {
		from = p.run
	}
	if name == "-" || name == "" && a.Word == "read" {
		from = cmp.Or(from, s.eye.run)
	}
	switch word := a.Word; word {
	case "add":
		r, err := s.add(name, from)
		return "%" + s.desk.Called(r), err
	case "hand":
		return "", s.handed(name)
	case "names":
		return s.names(), nil
	case "press":
		return "", s.press(name, from)
	case "read":
		p, err := s.named(name, from)
		if err != nil {
			return "", err
		}
		return p.read(), nil
	case "force", "type":
		if len(a.Args) < 2 {
			return "", errors.New("type what?")
		}
		text := strings.Join(a.Args[1:], " ")
		return "", s.typed(word, a.Args[0], text, from)
	case "what":
		r, err := s.desk.Means(name, from)
		return s.window(s.program(r)).says(), err
	case "away", "close", "full", "go", "loose", "move", "show":
		if name == "-" {
			name = ""
			if from, err = s.back(word, from); err != nil {
				return "", err
			}
		}
		if word == "close" {
			n, err := s.desk.Find(name, from)
			if err == nil && len(s.within(n.Run)) > 0 {
				s.end(n.Run)
				return "", nil
			}
		}
		return s.word(word, name, from)
	}
	return "", errors.New("no word " + a.Word)
}
