// fresh checks that a name is one word and new: programs find a pane by it.
func fresh(at, name string, named map[string]bool) error {
	why := ""
	switch {
	case !word(name):
		why = "a name is one word: letters, digits, - and _"
	case named[name]:
		why = "a second slot or tab by that name"
	}
	if why != "" {
		return fmt.Errorf("%s: %s: %s", at, name, why)
	}
	named[name] = true
	return nil
}
