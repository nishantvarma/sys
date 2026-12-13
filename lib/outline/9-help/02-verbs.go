// Verbs writes what a tool can be asked, a row each: its key, its verb, as a
// message says it (Key), and what it does. i %fm prints it (`sh/i`). A row
// that says nothing of itself is another's again, and is left out.
func Verbs(w io.Writer, rows [][3]string) {
	key, verb := 0, 0
	for _, r := range rows {
		if r[2] != "" {
			key = max(key, len(tty.Label(r[0])))
			verb = max(verb, len(r[1]))
		}
	}
	for _, r := range rows {
		if r[2] != "" {
			fmt.Fprintf(w, "%-*s  %-*s  %s\n", key,
				tty.Label(r[0]), verb, r[1], r[2])
		}
	}
}
