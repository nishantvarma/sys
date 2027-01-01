// size is a drag of edges of a group. Each goes as far as the hand, in the
// desk as it is laid now, if it is there still.
func (v *window) size(h *hand, in *desk.Spot,
	edges []desk.Edge) act {
	return func(d *desk.Desk) (desk.Run, error) {
		now, err := d.Lay(v.s.w, v.s.h)
		if err != nil {
			return in.Run, err
		}
		for _, e := range now.For(in.Run).Edges {
			n := h.by.X
			if e.Op == "/" {
				n = h.by.Y
			}
			if n != 0 && slices.ContainsFunc(edges,
				func(o desk.Edge) bool {
					return o.At == e.At
				}) {
				e.Size(n)
			}
		}
		return in.Run, nil
	}
}
