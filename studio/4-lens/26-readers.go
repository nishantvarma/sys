// readers are the ways the lens reads a thing into its parts, the right
// tool for each kind (readerOf): first a note's, for what outline.Noted
// says is a note, a name with no dot or markdown's, its parts as its
// writer marks them; then a program's, by its name's suffix: Go's, its
// declarations; Python's, its classes and defs, by page/py, a program, as
// pic is troff's. A reader joins as a line here.
var readers = []reader{
	{"", "a note", "its parts", outline.Parts, false},
	{".go", "Go", "its declarations", outline.Go, false},
	{".py", "Python", "its classes and defs", python, true},
}
