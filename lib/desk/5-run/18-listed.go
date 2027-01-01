// Listed is a line for each program of a host, in the order of the desk, as fr
// names says it, `%1: bash shell shown ended 1`: what it is called, what runs
// there, its group, and then in words how it is seen, if it is, and what is
// said besides: keys for the one with the eye, shown for one in sight, and
// before for what its group showed before that, or as it went out of sight.
func (d *Desk) Listed(host func(Run) Seen) string {
	var out []string
	s := d.tree()
	d.inside(s, anywhere)
	for _, k := range s.tabs() {
		is := host(k.Run)
		if is.Program == "" {
			continue
		}
		row := fmt.Sprintf("%%%s: %s %s", s.called(k.Run), is.Program,
			k.Run.Group)
		away := !slices.ContainsFunc(k.In.Shown(),
			func(o *Spot) bool { return host(o.Run).In })
		switch {
		case is.Eye:
			row += " keys"
		case is.In:
			row += " shown"
		case away && k.Shows(), !away && is.Before:
			row += " before"
		}
		if is.Says != "" {
			row += " " + is.Says
		}
		out = append(out, row)
	}
	return strings.Join(out, NL)
}
