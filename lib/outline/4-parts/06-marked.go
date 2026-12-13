// marked matches the mark that starts an item: a bullet, - * or +, or a
// number and a dot or a paren (group 2), then one space. Group 1 is the
// whole mark; a step's box and its spaces are group 3. A mark two spaces
// or more before its text is a row's name, as a key table's * is.
var marked = regexp.MustCompile(`^((?:[-*+]|([0-9]+[.)])) (\[[ x]\] +)?)[^ ]`)
