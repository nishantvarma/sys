func paneOf(name string) (string, error) {
	win, err := target()
	if err != nil {
		return "", err
	}
	return slotPane(&tmux{}, win, name)
}
