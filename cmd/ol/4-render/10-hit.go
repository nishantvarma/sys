// hit matches a row a search says, path:line: and its text, by its address.
var hit = regexp.MustCompile(`^([^:]*:[0-9]+(?:,[0-9]+)?):`)
