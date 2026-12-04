// leads is the address the part named id starts with, past its mark: a
// link's where it points, else its text, what stands in backticks
// (`outline/parts.go:/of kind addr/`); "" for a part that starts with
// anything else, or for none by that id.
func leads(n *outline.Node, id string) string {
	for _, k := range n.Kids {
		if k.ID != id {
			if a := leads(k, id); a != "" {
				return a
			}
			continue
		}
		rs := k.Runs
		if len(rs) > 0 && rs[0].Kind == "mark" {
			rs = rs[1:]
		}
		if len(rs) == 0 || rs[0].Kind != "addr" {
			return ""
		}
		return cmp.Or(rs[0].To, rs[0].Text)
	}
	return ""
}
