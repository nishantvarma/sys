// click is what the left button does on rune at of a text's line id: a press,
// by its name (tty.Clicks), or a drag.
func (a *app) click(name, id string, at int) {
	if !a.asking && id != "" {
		a.key(outline.Key{Name: name, Node: id, At: at})
	}
}
