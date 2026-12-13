// handle does one piece of news on the window's thread. It returns what to put
// on the clipboard, and whether the window is done.
func (s *fr) handle(e news) (copied string, done bool) {
	switch {
	case e.ask != nil:
		s.answer(e.ask, e.to)
	case e.took != nil:
		e.took.cur = state.Read(state.Path("cur", "none"))
	case e.p == nil:
		// cur changed: a size wakes a program to chase it, and a
		// terminal's shell is sent none
		for _, p := range s.order {
			if !p.gone && p.out != nil && p.cols > 0 {
				size := object{"w": p.cols, "h": p.high}
				p.send("size", size)
			}
		}
	case e.paste != "":
		if !e.p.gone {
			e.p.pasteLive(e.paste)
		}
	case e.out != nil:
		// what a console gets while its program acts on a key, not
		// drawn or asked since, is what the key ran: the console comes
		// to the front until the program draws again (lower). What it
		// gets at rest waits behind
		t := e.p.term
		if e.p.cons != nil {
			t = e.p.cons
			if e.p.acting {
				e.p.term = t
			}
		}
		t.Write(e.out)
		s.rang = t.Rang() || s.rang
		e.p.told = e.p.told || !e.p.idle && !s.seen(e.p)
	case e.ended:
		// the face's end, fm's, ends the frame and so each program.
		// But while ed names unsaved work, which a y to fm's q
		// clears, fm ended some other way, a crash say, and the frame
		// stays for ed to save. Another pane's end is its own: a tab
		// gives its place to the next (drop), and the eye moves on
		e.p.gone = true
		if s.drop(e.p) {
			break
		}
		if e.p == s.face && state.Read(s.unsaved) == "" {
			return "", true
		}
		if s.order[s.eye] == e.p {
			s.focus(s.eye)
		}
	case e.m.Draw != nil:
		d := e.m.Draw
		if d.Tree == nil { // the tree drawn last, its cursor moved
			outline.Place(e.p.tree, d.Cur)
			d.Tree = e.p.tree
		} else if ids := changed(e.p.tree, d.Tree); len(ids) > 0 {
			e.p.changed, e.p.since = ids, time.Now()
		}
		outline.Keep(d.Tree, e.p.tree, d.Head, d.Tail)
		e.p.tree, e.p.status, e.p.state = d.Tree, d.Status, d.State
		e.p.acting = false
		if e.p.term != nil && e.p.term == e.p.cons {
			s.lower(e.p)
		}
		e.p.layout()
	case e.m.Ask != nil:
		ask := e.m.Ask
		e.p.asking, e.p.one = !ask.Key, ask.Key
		e.p.prompt, e.p.answer = ask.Prompt, ask.Def
		e.p.at = len([]rune(ask.Def))
		e.p.acting = false
	case e.m.Copy != nil:
		return e.m.Copy.Text, false
	}
	return "", false
}
