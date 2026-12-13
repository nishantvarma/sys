// sign is the mark before an item's or a step's text, and its colour: its
// writer's number, else a dot; a step's box, ticked when done. "" for any
// other kind.
func sign(n *outline.Node) (string, string) {
	num := ""
	if len(n.Runs) > 0 && n.Runs[0].Kind == "mark" {
		num = n.Runs[0].Text
	}
	switch {
	case n.Kind == "item" && num != "":
		return num, palette.Faint
	case n.Kind == "item":
		return "• ", palette.Faint
	case n.Kind != "step":
		return "", ""
	case slices.Contains(n.Tags, "done"):
		return "☑ " + num, palette.Plus
	}
	return "☐ " + num, palette.Faint
}
