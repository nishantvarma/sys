// leader is the mark a line of a program's comment leads with: its
// indent, then // or #, and a space. It is "" for a line that is no
// comment: code, a directive such as //go:build, a #!, or a line of a
// code block, // and a tab, as gofmt writes one.
func leader(line string) string {
	body := strings.TrimLeft(line, " "+TAB)
	for _, m := range []string{"// ", "# "} {
		if strings.HasPrefix(body, m) {
			return line[:len(line)-len(body)] + m
		}
	}
	return ""
}
