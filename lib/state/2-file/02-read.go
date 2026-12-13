// Read is a state file's line, empty when there is none yet.
func Read(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	s, _, _ := strings.Cut(string(b), NL)
	return strings.TrimSpace(s)
}
