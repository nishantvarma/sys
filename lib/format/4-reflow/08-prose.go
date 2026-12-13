// prose is whether part p, under up, is prose that Reflow refills: a
// paragraph, a note's title among them, but not a row's text, which is the
// row's; an item, a step, or a row.
func prose(p, up *outline.Node) bool {
	switch p.Kind {
	case "para", "title":
		return up == nil || up.Kind != "row" || up.ID != p.ID
	case "item", "step", "row":
		return true
	}
	return false
}
