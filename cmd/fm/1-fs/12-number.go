// number is the digits and dash a name starts with, as 02- of 02-taxes, or
// empty. It orders a todo's nodes and a tangle tree's chunks
// (`doc/design/todo.md:/the NN- of a name/`).
func number(name string) string {
	rest := strings.TrimLeft(name, "0123456789")
	if rest == name || !strings.HasPrefix(rest, "-") {
		return ""
	}
	return name[:len(name)-len(rest)+1]
}
