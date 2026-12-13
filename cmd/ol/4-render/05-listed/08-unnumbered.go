// unnumbered is a name with its NN- off, for that is only its place in its
// list (`doc/design/todo.md:/the NN- of a name/`): 04-invoice is invoice.
func unnumbered(name string) string {
	rest := strings.TrimLeft(name, "0123456789")
	if rest != name && strings.HasPrefix(rest, "-") {
		return rest[1:]
	}
	return name
}
