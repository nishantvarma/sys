// stand is what has the panes in sight be those of the groups, in their order,
// and in says which these are then. A pane that takes the place of another is
// swapped for it, and has its size at once; if that is of its group, it keeps
// the name as the one before. Where there are more, panes are joined, each
// once all are tiled, or tmux finds no space; where fewer, some broken off.
func (h *host) stand(groups []*desk.Spot) (do [][]string, in []*pane) {
	in = h.sight()
	for i, g := range groups {
		p := h.pane(h.one(g))
		j := slices.Index(in, p)
		switch {
		case i == j:
		case i == len(in):
			to := h.id
			if i > 0 {
				to = in[i-1].id
			}
			do = append(do,
				[]string{"select-layout", "-t", h.id, "tiled"},
				[]string{"join-pane", "-d", "-s", p.id, "-t",
					to})
			in = append(in, p)
		default:
			was := in[i]
			do = append(do, []string{"swap-pane", "-d", "-Z", "-s",
				p.id, "-t", was.id})
			if j >= 0 {
				in[j] = was
			} else if was.in == p.in {
				do = append(do, set(p.id, "@before",
					was.run.Path()))
			}
			in[i] = p
		}
	}
	for _, p := range in[len(groups):] {
		if p.in != "" {
			do = append(do, []string{"break-pane", "-d", "-s",
				p.id, "-t", back(h.id)})
		}
	}
	return do, in[:len(groups)]
}
