// link matches markdown's [text](to) or a web address. Punctuation that
// ends a sentence or a clause after an address is not part of it.
var link = regexp.MustCompile(`\[([^\]]+)\]\(([^\s()]+)\)|` +
	`https?://[^\s<>()\x60]*[^\s<>()\x60.,;:!?'"]`)
