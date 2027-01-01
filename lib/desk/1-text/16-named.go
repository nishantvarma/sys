// named is the line of a list that has a name, or nil. The line that says the
// list's shape is the one that has "".
func named(list []*Line, name string) *Line {
	for _, l := range list {
		if l.Name == name {
			return l
		}
	}
	return nil
}
