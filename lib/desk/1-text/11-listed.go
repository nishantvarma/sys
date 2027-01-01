// listed is a line as a list of sys has it, a.md:3: words, and what stands
// before the words is its name.
var listed = regexp.MustCompile(
	`^( *)([^\s=#]\S*?(?: \S+?)*?)(?::\s|(:\d+(?:,\d+)?):)`)
