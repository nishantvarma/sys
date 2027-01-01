// Within is p moved, and cut where it must be, to stand in a room.
func (p Place) Within(room Place) Place {
	p.W, p.H = max(1, min(p.W, room.W)), max(2, min(p.H, room.H))
	p.X = max(room.X, min(p.X, room.X+room.W-p.W))
	p.Y = max(room.Y, min(p.Y, room.Y+room.H-p.H))
	return p
}
