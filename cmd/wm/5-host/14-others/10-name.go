// name is what the line of a window is called, by its class in small letters,
// with a - for what no name has. So fr names says what runs there, too.
func (o *other) name() string {
	return cmp.Or(strings.Trim(strings.Map(func(r rune) rune {
		if strings.ContainsRune(
			"abcdefghijklmnopqrstuvwxyz0123456789._-", r) {
			return r
		}
		return '-'
	}, strings.ToLower(o.By.Class)), "._-"), "window")
}
