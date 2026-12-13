// readers are the lens's readers, one for each kind of thing (readerOf): the
// note's first, then the rest by the name's suffix.
var readers = []reader{
	{"", "a note", "its parts", outline.Parts, false},
	{".go", "Go", "its declarations", outline.Go, false},
	{".py", "Python", "its classes and defs", python, true},
}
