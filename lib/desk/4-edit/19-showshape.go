// showShape shows a shape that a text says, in the first group that has all
// its names, by their paths or after a % too; those that from is in go first.
// It says which that shows there had the eye last.
func (d *Desk) showShape(text string, from *Spot) (Run, error) {
	for _, g := range append(from.around(), from.desk().All()...) {
		if g.In == nil || g.Kids == nil {
			continue
		}
		p, err := readShape(strings.ReplaceAll(text,
			g.Run.Path()+"/", ""))
		if err != nil {
			return Run{}, err
		}
		if !slices.ContainsFunc(p.words(), func(w *Part) bool {
			w.Word = strings.TrimPrefix(w.Word, "%")
			return w.Word != "_" && g.kid(w.Word) == nil &&
				d.called(w.Word) == nil
		}) {
			if err := d.pose(g, p); err != nil {
				return Run{}, err
			}
			return d.Used(g.Shown())[0].Run, nil
		}
	}
	return Run{}, fmt.Errorf("no group has %s", text)
}
