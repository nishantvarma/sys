// click is a press on rune at of a text's line id.
func (a *app) click(id string, at int) {
	if !a.asking && id != "" {
		a.send("key", outline.Key{Node: id, At: at})
	}
}
