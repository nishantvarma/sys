// slotPane is the pane in the place of the slot called name.
func (w window) slotPane(name string) (string, error) {
	tps, err := w.tabsOf(name)
	if err != nil {
		return "", err
	}
	if at := place(tps, ""); at >= 0 {
		return tps[at].pane, nil
	}
	return "", fmt.Errorf("no slot or tab %s in window %s", name, w.id)
}
