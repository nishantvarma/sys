// addressed is the whole address c says a word has, repo:hash for a commit, a
// path for a pronoun (`sh/c:/print the address whole/`), or the word as it
// came where it has none.
func addressed(word string) string {
	out, _ := exec.Command("c", "-a", word).Output()
	return cmp.Or(strings.TrimSpace(string(out)), word)
}
