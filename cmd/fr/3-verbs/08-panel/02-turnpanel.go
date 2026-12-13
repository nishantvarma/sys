// turnPanel hides the panel of the frame a pane is in, or shows it.
func turnPanel(pane string, words []string) error {
	w, err := frameOf(pane)
	if err != nil {
		return err
	}
	slot := w.panel()
	if slot == "" {
		return errors.New("the frame has no panel")
	}
	tps, err := w.tabsOf(slot)
	if err != nil {
		return err
	}
	shown := place(tps, "") >= 0
	hide := shown
	if len(words) == 1 {
		hide = words[0] == "hide"
	}
	switch {
	case hide && shown:
		return w.hide(slot)
	case !hide && !shown && len(tps) > 0:
		return w.goTo(w.shows(tps)[0])
	}
	return nil
}
