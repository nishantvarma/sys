// bars sets a slot's tab line, @bar, on each of its panes, lighting its
// own tab, and says which tabs are now out of sight (unsee). A terminal's
// name is there without its %, as diff is for %diff, and after a name its
// label. Once any slot has a line, the window draws @bar on every top border,
// empty over a pane with none.
func (w window) bars(slot string) error {
	if err := w.unsee(); err != nil {
		return err
	}
	tps, err := w.tabsOf(slot)
	if err != nil {
		return err
	}
	panel := slot == w.panel()
	var names []string
	for _, tp := range tps {
		names = append(names, strings.TrimSpace(
			strings.TrimPrefix(tp.Name, "%")+" "+tp.Label))
	}
	for i, tp := range tps {
		if err := set("-p", tp.pane, "@bar",
			bar(names, i, panel)); err != nil {
			return err
		}
	}
	if bar(names, 0, panel) == "" {
		return nil
	}
	return set("-w", w.id, "pane-border-status", "top",
		"pane-border-format", "#{@bar}")
}
