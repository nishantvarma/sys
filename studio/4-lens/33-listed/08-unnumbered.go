// unnumbered is a name with its NN- off, which is only its place in its
// list, as the todo reads a name (`design/todo:/the NN- of a name/`), and
// page/list: 04-invoice is invoice.
func unnumbered(name string) string {
	rest := strings.TrimLeft(name, "0123456789")
	if rest != name && strings.HasPrefix(rest, "-") {
		return rest[1:]
	}
	return name
}
