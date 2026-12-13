// number is the digits and dash a name starts with, as 02- of 02-taxes, or
// empty. It orders a todo's nodes and a tangle tree's chunks
// (`doc/design/todo.md:/the NN- of a name/`).
func number(name string) string {
	i := 0
	for i < len(name) && name[i] >= '0' && name[i] <= '9' {
		i++
	}
	if i == 0 || i == len(name) || name[i] != '-' {
		return ""
	}
	return name[:i+1]
}
