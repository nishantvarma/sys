// bound is the act of a key named as frameKeys names it, or nil.
func bound(name string) func(*window) {
	for _, b := range frameKeys {
		if b.key == name {
			return b.act
		}
	}
	return nil
}
