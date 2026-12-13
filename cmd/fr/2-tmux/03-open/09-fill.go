// fill starts in each slot's pane what its first tab runs, and says on the
// pane whose it is: @slot, how the verbs find it (`doc/design/mouse.md`), @tab
// and @frame. Tabs and the panel stay dead when their program ends, so
// closeVerb can show the next tab.
func (o *opening) fill() error {
	for _, s := range leaves(o.slots) {
		pane, tab := o.panes[s], s.tabs[0].name
		if s.cmd != "" {
			run := append([]string{"respawn-pane", "-k", "-t",
				pane, "-c", o.dir}, told(s, o.win)...)
			if _, err := tmux(append(run, s.cmd)...); err != nil {
				return err
			}
		}
		if s == o.panel && tab == s.name {
			tab = pane // as newTab names the rest
		}
		says := []string{"@slot", s.name, "@tab", tab,
			"@frame", o.win.id}
		if s == o.panel || len(s.tabs) > 1 {
			says = append(says, "remain-on-exit", "on")
		}
		if err := set("-p", pane, says...); err != nil {
			return err
		}
	}
	return nil
}
