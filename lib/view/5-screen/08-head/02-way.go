// way is the folders down to the cursor's file, as crumbs says them, and the
// parts of it that the cursor is in, or on: those that hold others, and what a
// program declares. In a tree of no file, or on a row that is a path, as in a
// folder, it is the way to that.
func (v *Term) way() []step {
	n := v.last
	if rows := v.rows(); len(rows) > 0 {
		n = rows[v.curRow(rows)]
	}
	var out []step // the innermost first
	for ; n != v.last; n = v.up[n] {
		_, line := tree.Address(n.ID)
		if line == 0 && tree.Placed(n.ID) {
			break
		}
		if len(holds(n)) > 0 || declares(n) {
			is, _, _ := strings.Cut(name(n), "  ") // less a tally
			out = append(out, step{is, " / ", n.ID})
		}
	}
	path, sep := n.ID, " / "
	if len(out) > 0 {
		sep = " : "
	}
	names := v.crumbs(path)
	slices.Reverse(names)
	for _, name := range names {
		out = append(out, step{name, sep, path})
		path, sep = filepath.Dir(path), " / "
	}
	slices.Reverse(out)
	return out
}
