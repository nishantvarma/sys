// tell has tmux show the groups, by one command, drawn once, and notes them.
//
// tmux gets a layout only where that is another than the last, or the panes
// are more, or fewer. So a border that you dragged stays while names take
// turns; and the layout is yours while a pane that you split off stands there.
func (h *host) tell(layout string, groups []*desk.Spot, at desk.Run) error {
	var has desk.Run
	was, yours := h.sight(), false
	for _, p := range h.panes {
		if p.eye {
			has = p.run
		}
		yours = yours || p.seen && p.name == ""
	}
	do, gone := h.keep()
	by, _ := json.Marshal(h.desk.By)
	do = append(do, []string{"set", "-w", "-t", h.id, "@by", string(by)})
	moves, in := h.stand(groups)
	do = append(do, moves...)
	for i, p := range in {
		do = append(do, set(p.id, "@tag", h.border(groups[i], p)))
	}
	do = append(do, gone...)
	if (layout != h.layout || len(in) != len(was)) && !yours {
		do = append(do, []string{"select-layout", "-t", h.id, layout},
			[]string{"set", "-w", "-t", h.id, "@layout", layout})
	}
	if h.stays {
		at = has
	}
	if p := cmp.Or(h.on(in, at), h.on(in, has)); p != nil {
		// not where it is there, for the pointer jumps after it
		// (`tmux/conf:/after-select-pane/`)
		do = append(do, []string{"if", "-F", "-t", h.id,
			"#{!=:#{pane_id}," + p.id + "}",
			"select-pane -Z -t " + p.id})
	}
	if h.zooms {
		do = append(do, []string{"resize-pane", "-Z", "-t", h.id})
	}
	if _, err := together(do...); err != nil {
		return err
	}
	return h.note(in)
}
