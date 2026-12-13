// leads is the address the part named id starts with, past its mark: a link's
// target, else what stands in backticks
// (`lib/outline/4-parts/01-parts.go:/of kind addr/`).
func leads(t *outline.Node, id string) string {
	way := trail(t.Kids, id)
	if way == nil {
		return ""
	}
	rs := way[len(way)-1].Runs
	if len(rs) > 0 && rs[0].Kind == "mark" {
		rs = rs[1:]
	}
	if len(rs) == 0 || rs[0].Kind != "addr" {
		return ""
	}
	return cmp.Or(rs[0].To, rs[0].Text)
}
