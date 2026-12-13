// meant matches a line of markdown that is more than words, so that no other
// may join it: it holds two spaces, as columns do and a line's break, or ends
// in a backslash; it starts as a quote, html or a link's definition does; or
// it has no word in it.
var meant = regexp.MustCompile(`\S  |\\$|^ *([><]|\[[^\]]+\]:)|^[^\pL\pN]*$`)
