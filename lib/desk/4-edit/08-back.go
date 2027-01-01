// back is what one does that goes: those beside it that were put away for it
// come back, or are away for the one that itself was. It says what a shape has
// in its place: where it stood alone the one that did so before it, or a _.
func (d *Desk) back(n *Spot) string {
	is, alone := "_", n.In.Line.shaped().Shape == n.Line.Name
	for _, k := range n.In.Kids {
		path, by := k.Run.Path(), n.Run.Path()
		if d.By[path] != by || k.Line.Mark == "+" {
			continue
		}
		if d.By[path] = d.By[by]; n.Line.Mark == "-" {
			continue
		}
		if alone {
			is = k.Line.Name
		}
		k.Line.Mark = ""
	}
	return is
}
