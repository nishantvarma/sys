// bound is the act of a key named as windowKeys names it, or nil. A digit
// after the prefix goes to the tab of that name, and a key that needs no
// prefix does there what it does alone, for a tab that another program fills.
func bound(name string) func(*window) {
	n, after := strings.CutPrefix(name, "` ")
	if after && len(n) == 1 && "1" <= n && n <= "9" {
		return say("go", n)
	}
	for _, b := range windowKeys() {
		if b.key == name {
			return b.act
		}
	}
	if after {
		return bound(n)
	}
	return nil
}
