// told does a verb said in a message, of the lines its node names, whole, or
// with none of what is selected. Its text is the line the verb would ask for.
// It is no change of the person's, so . does not say it again.
func (e *editor) told(ev outline.Key) {
	all := verbs()
	i := slices.IndexFunc(all, func(s saying) bool {
		return s.verb == ev.Verb
	})
	path, from, to := outline.Lines(ev.Node)
	switch {
	case i < 0:
		e.msg = "no verb " + ev.Verb
		return
	case ev.Node != "" && path != e.where():
		e.msg = "gone: " + ev.Node
		return
	case to > e.b.rows():
		e.msg = fmt.Sprintf("it ends at line %d", e.b.rows())
		return
	}
	if e.mode == e.ins {
		e.leaveInsert()
	}
	e.count, e.unkept = 0, true
	if from > 0 {
		e.ext = false
		e.selectLines(from-1, to-1)
	}
	if ev.Text != "" {
		e.fed = []tty.Key{{Name: tty.KPaste, Text: ev.Text}}
	}
	all[i].act(e)
	e.fed = nil
}
