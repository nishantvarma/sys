// part splits the pane of the first of two slots between both, down or across:
// the first keeps the pane, and the second takes its share of it. A slot of
// two slots is split in turn, the other way.
func (o *opening) part(slots []*slot, across bool) error {
	pane := o.panes[slots[0]]
	if len(slots) > 1 {
		way := "-v"
		if across {
			way = "-h"
		}
		p, err := tmux("split-window", "-d", way, "-t", pane, "-l",
			strconv.Itoa(slots[1].share)+"%", "-c", o.dir, "-P",
			"-F", "#{pane_id}")
		if err != nil {
			return err
		}
		o.panes[slots[1]] = p
	}
	for _, s := range slots {
		if len(s.kids) == 0 {
			continue
		}
		o.panes[s.kids[0]] = o.panes[s]
		if err := o.part(s.kids, !across); err != nil {
			return err
		}
	}
	return nil
}
