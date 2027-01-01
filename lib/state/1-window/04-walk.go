// Walk makes this the address after it in these, for way ], the one before,
// for [, or what it was, for -, as c does at a prompt
// (`sh/c:/go to the next of these/`), and says why where there is none. A tool
// that follows cur then goes there.
func Walk(way string) error {
	out, err := exec.Command("c", way).CombinedOutput()
	if err != nil {
		said := strings.TrimSpace(string(out))
		return errors.New(strings.TrimPrefix(said, "c: "))
	}
	return nil
}
