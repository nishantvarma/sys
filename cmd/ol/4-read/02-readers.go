// readers are the lens's readers, one for each kind of thing (readerOf): the
// note's first, then the rest by the name's suffix.
var readers = []reader{
	{"", "a note", "its parts", lang.Parts, false},
	{".go", "Go", "its declarations", lang.Go, false},
	{".py", "Python", "its classes and defs", lang.Python, true},
}
