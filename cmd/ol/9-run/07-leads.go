// leads is the address the part named id starts with, past its mark: a link's
// target, else what stands in backticks
// (`lib/outline/4-parts/01-parts.go:/of kind addr/`).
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
