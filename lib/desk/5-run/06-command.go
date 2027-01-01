// Command is how a text is run in a terminal: a shell of yours by sh, for its
// words are quoted so (`sh/spawn:/printf/`), and any other by rc, under sh. As
// a terminal closes it tells only the program that leads there, and the rest
// as that one ends. rc waits on for its command then, and both would stay. sh
// leaves the keys ^C and ^\ to what runs.
func Command(text string) []string {
	if Terminal(text) {
		return []string{"sh", "-c", "exec " + text}
	}
	return []string{"sh", "-c", `trap : INT QUIT; rc -c "$0"; exit`, text}
}
