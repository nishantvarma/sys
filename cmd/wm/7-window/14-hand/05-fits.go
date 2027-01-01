// fits gives a group on the desk the size of what shows there and of its tag,
// each name on it whole, as far as the room goes. Its corner stays, and so
// does all of one that shows nothing, as when a press has it run again.
func fits(group desk.Run) func(*window) {
	return func(v *window) {
		g := v.s.screen.For(group) // as the text has it by then
		p, to, room := v.s.on(group), g.At, v.s.desk.Room
		room.W, room.H = room.X+room.W-to.X, room.Y+room.H-to.Y
		w, h := p.needs(room.W, room.H-1)
		if w == 0 {
			return
		}
		tag, all := 0, *g
		all.At.W = room.W
		for _, n := range v.tag(&all) {
			tag += tty.Width(n.Text) + 2
		}
		// what the group has beside this tab, it keeps
		at := v.s.spot(p.run).At
		to.W = min(max(to.W-at.W+w, tag), room.W)
		to.H = min(to.H-at.H+h, room.H)
		v.s.edit(func(d *desk.Desk) (desk.Run, error) {
			return group, d.Put(g.Line.Name, to)
		})
	}
}
