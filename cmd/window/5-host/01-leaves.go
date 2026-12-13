// The host holds fr's frame. Each slot runs a program at the other end of
// a pipe speaking -s, or a shell in a terminal of the window's own (4-term).

// leaves are the slots of a frame: its rooms, at any depth, that are not split
// further, in reading order.
func leaves(rooms []tabs.Room) []tabs.Room {
	var out []tabs.Room
	for _, r := range rooms {
		if len(r.Kids) == 0 {
			out = append(out, r)
		}
		out = append(out, leaves(r.Kids)...)
	}
	return out
}
