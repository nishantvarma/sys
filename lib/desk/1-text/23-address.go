// address is an address whole, in two: its path from the root, and where in
// the file it is. A url is whole as it stands.
func address(text string) (path, at string) {
	if strings.Contains(text, "://") {
		return text, ""
	}
	if m := lined.FindStringSubmatch(text); m != nil {
		text, at = m[1], m[2]
	}
	if in, ok := strings.CutPrefix(text, "~/"); ok {
		text = filepath.Join(os.Getenv("HOME"), in)
	}
	text, _ = filepath.Abs(text)
	return text, at
}
