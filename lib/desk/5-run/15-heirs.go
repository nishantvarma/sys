// Heirs says for each run of the text before this what it is here, where its
// program goes on; one that is not here has none. That is the one of the same
// name, where that runs the same. The rest go to what came, and runs the same:
// one of the same name, in a group that is called another now, or else one in
// the same group, or else the first. One is for an address, and for another
// runs anew, but where its line went to a group that has another. What a line
// had goes to no name of the desk's kind, and these come after the lines. By
// goes on as well, by the paths here, where a group is the one that has the
// first of its tabs, and one that came since is itself.
func (d *Desk) Heirs(before *Desk) map[Run]Run {
	is, paths := map[Run]Run{}, map[string]string{}
	now := d.tree()
	was, came := before.tree().tabs(), now.tabs()
	for pass, alike := range []func(w, n Run) bool{
		func(w, n Run) bool { return w.Path() == n.Path() },
		func(w, n Run) bool { return w.Name == n.Name },
		func(w, n Run) bool { return w.Group == n.Group },
		func(w, n Run) bool { return true },
		func(w, n Run) bool { return true }, // and what else may
	} {
		for _, w := range was {
			i := slices.IndexFunc(came, func(k *Spot) bool {
				w, n := w.Run, k.Run
				went := pass == 4 && w.Group != n.Group &&
					slices.Contains(d.all, k.Line)
				return w.Text == n.Text && alike(w, n) &&
					(w.Of == n.Of || went) &&
					(w.Group == "" && pass == 4 ||
						w.Group != "" && n.Group != "")
			})
			if _, had := is[w.Run]; had || i < 0 {
				continue
			}
			is[w.Run] = came[i].Run
			for o, n := w, came[i]; o != nil && n != nil; {
				path := o.Run.Path()
				paths[path] = cmp.Or(paths[path], n.Run.Path())
				o, n = o.In, n.In
			}
			came = slices.Delete(came, i, i+1)
		}
	}
	for path, by := range before.By {
		if paths[by] == "" && now.of(by) != nil {
			paths[by] = by
		}
		if path, by = paths[path], paths[by]; path != "" && by != "" {
			d.By[path] = by
		}
	}
	return is
}
