// params matches the end of a declaration's name, a letter, or the ] of a
// generic one, and the ( that starts its parameters (within). The ( of a
// method's receiver has neither before it.
var params = regexp.MustCompile(`[\w\]]\(`)
