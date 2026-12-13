// apart is whether a blank line stands between prev and n. One does between
// kinds, items and steps counting as one, and around a block or a part that
// holds or shows rows. Leaves of one kind stand together, so a table's lines
// and a log's graph stay unbroken.
func (v *Term) apart(prev, n *outline.Node) bool {
	alone := func(p *outline.Node) bool {
		set := (p.Kind == "code" || p.Kind == "table") && v.inWhole(p)
		block := p.Kind == "para" || set
		parent := len(branches(p)) > 0
		return block || parent || len(v.under(p)) > 0
	}
	return !together(prev.Kind, n.Kind) || alone(prev) || alone(n)
}
