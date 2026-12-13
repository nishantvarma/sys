// told does a verb said in a message. One that takes a noun is of the lines
// its node names, whole, or of them all where it names the text alone, or with
// no node of what is selected. Its text is the line the verb would ask for. It
// is no change of the person's, so . does not say it again.
func (e *editor) told(ev outline.Key) {
	e.msg = ""
	said, ok := bound(ev.Verb)
	path, from, to := outline.Lines(ev.Node)
	switch {
	case !ok:
		e.msg = "no verb " + ev.Verb
		return
	case ev.Node != "" && path != e.where():
		e.msg = "gone: " + ev.Node
		return
	case to > e.b.rows():
		e.msg = fmt.Sprintf("it ends at line %d", e.b.rows())
		return
	}
	if e.mode == insert {
		e.leaveInsert()
	}
	e.count, e.unkept = 0, true
	if said.noun && ev.Node != "" {
		e.ext = false
		if from == 0 {
			from, to = 1, e.b.rows()
		}
		e.selectLines(from-1, to-1)
	}
	if ev.Text != "" {
		e.fed = []tty.Key{{Name: tty.KPaste, Text: ev.Text}}
	}
	said.act(e)
	e.fed = nil
}
