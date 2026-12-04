// handle does one piece of news, on the window's thread: what to put on the
// clipboard, if anything, and whether the window is done
func (s *studio) handle(e news) (copied string, done bool) {
	switch {
	case e.ask != nil:
		s.answer(e.ask, e.to)
	case e.p == nil:
		// cur changed: a size wakes a program to chase it, a
		// terminal's shell none
		for _, p := range s.order {
			if !p.gone && p.out != nil && p.cols > 0 {
				size := object{"w": p.cols, "h": p.high}
				p.send("size", size)
			}
		}
	case e.out != nil:
		// what writes on a program's console while the program acts on
		// a key, not drawn since, is what it runs: the console comes
		// to the front, as a child takes fm's own pane in tmux, until
		// the program draws again (lower); written at rest it waits
		// behind
		t := e.p.term
		if e.p.cons != nil {
			t = e.p.cons
			if e.p.acting {
				e.p.term = t
			}
		}
		t.Write(e.out)
	case e.ended:
		// the face's end, fm's, ends the frame: the window goes, and
		// with it each program's view, so each ends. But while ed
		// names work it holds unsaved, which fm's second q takes
		// away, fm ended some other way, as a crash ends it, and the
		// frame stays for ed to save. Another's end is its own: a
		// tab gives its place to the next (drop), and the eye moves
		// on from it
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
		}
		e.p.tree, e.p.status, e.p.state = d.Tree, d.Status, d.State
		e.p.acting = false
		if e.p.term != nil && e.p.term == e.p.cons {
			s.lower(e.p)
		}
		e.p.layout()
	case e.m.Ask != nil:
		ask := e.m.Ask
		e.p.asking, e.p.prompt, e.p.answer = true, ask.Prompt, ask.Def
		e.p.at = len([]rune(ask.Def))
	case e.m.Copy != nil:
		return e.m.Copy.Text, false
	}
	return "", false
}
