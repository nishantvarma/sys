// kindOf is the kind c says the word names, empty for none.
func kindOf(word string) string {
	out, _ := exec.Command("c", "-k", word).Output()
	return strings.TrimSpace(string(out))
}
