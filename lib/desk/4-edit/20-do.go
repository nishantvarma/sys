// Do does a word of fr that changes the text, at the name that it says, or
// with none at the group that it is said from:
//
//	away   it is put away, or comes back; and so is all that a pattern fits
//	close  its line goes, but where others are in it only what it runs
//	       itself, a terminal or a window; with no name a terminal's, or
//	       else the group's
//	full   it has the place of all beside it, or gives that back
//	go     it shows, and alone where it did not
//	loose  it lies where it stands, or goes back; so do all of a pattern
//	move   it goes to a group, which is named after it and two blanks; or
//	       where that names nothing it is called so
//	press  as go, but a group's own name takes off the shape that it has
//	show   it shows alone, or a shape of a group's names does
//
// A shape with a + stays, and there none is alone (show). A name of the desk's
// kind gets a line there first. It says which name that was.
func (d *Desk) Do(word, name string, from Run) (at Run, err error) {
	s, to := d.tree(), ""
	if word == "move" {
		name, to, _ = strings.Cut(name, "  ")
	}
	n, err := d.Find(name, from)
	if err != nil {
		all := d.Used(s.like(name))
		switch {
		case word == "show" && name != "":
			return d.showShape(name, s.For(from))
		case word == "away" && len(all) > 0:
			return all[0].Run, d.mark("-", all...)
		case word == "loose" && len(all) > 0:
			return d.loose(all...)
		}
		return at, err
	}
	at = n.Run
	if word == "go" || word == "press" || word == "show" {
		switch {
		case n.In.In == nil && n.Kids == nil:
			l := n.Line
			return d.Do(word, "", d.New(l.Name, l.Text, l.At))
		case n.Kids == nil:
		case at.Text != "":
			n = n.Kids[0] // what the group is itself is a tab
		case word == "press" && n.Line.says() != "":
			d.reshape(n.Line, "")
		}
		d.inside(n.In, anywhere) // what is wrong there show says
		return at, d.show(n, word == "show" || !n.Shows())
	}
	if name == "" && !(word == "close" && Terminal(at.Text)) {
		n = s.For(Run{Group: from.Group})
	}
	if !n.written() {
		return at, fmt.Errorf("%s is on no line of the desk",
			n.Line.Name)
	}
	switch word {
	case "away":
		err = d.mark("-", n)
	case "close":
		if l := n.Line; len(l.List()) > 0 &&
			(Terminal(l.Text) || Window(l.Text) != 0) {
			l.Text = "" // it is a group of the others then
			l.rename(l.Name, "_")
		} else {
			d.spares(func() { d.drop(n, nil) })
		}
	case "full":
		err = d.mark("+", n)
	case "loose":
		return d.loose(n)
	case "move":
		g, err := d.Find(to, from)
		if err != nil {
			return d.call(n, strings.TrimPrefix(to, "%"))
		}
		return d.move(n, g, nil)
	}
	return at, err
}
