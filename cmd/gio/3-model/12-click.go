// click is a press on node id, or on rune at of a text's line id. On a view, a
// second press on the row soon after is enter.
func (a *app) click(id string, at int) {
	if a.asking || id == "" {
		return
	}
	if a.isText() {
		a.send("key", outline.Key{Node: id, At: at})
		return
	}
	name := ""
	if id == a.clicked && time.Since(a.clickedAt) < 400*time.Millisecond {
		name = tty.KEnter
	}
	a.clicked, a.clickedAt = id, time.Now()
	a.key(name, id)
}
