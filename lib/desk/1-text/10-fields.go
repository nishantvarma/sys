// fields are a line's indent, name, place with a mark or either alone, shape
// and text. Two blanks or more part one from the next, or one after a mark.
var fields = regexp.MustCompile(`^( *)(?:([^\s=#]\S*(?: \S+)*)(?:  +|$))?` +
	`(?:(?:([-+]) +)?(\d+,\d+ \d+x\d+)(?:  +|$)|([-+])(?: +|$))?` +
	`(?:= (\S+(?: \S+)*)(?:  +|$))?(.*)$`)
