// readers are the lens's readers, one for each kind of thing (readerOf): the
// note's first, then the rest by the name's suffix.
var readers = []reader{
	{"", "a note", "its parts", format.Parts, false},
	{".go", "Go", "its declarations", format.Go, false},
	{".py", "Python", "its classes and defs", format.Python, true},
}
