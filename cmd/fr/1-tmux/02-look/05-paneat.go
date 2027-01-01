// paneAt is the pane that a target means, or nil.
func paneAt(target string) *pane {
	line, err := fact(target, facts)
	if err != nil || strings.HasPrefix(line, TAB) {
		return nil
	}
	return paneOf(line, "")
}
