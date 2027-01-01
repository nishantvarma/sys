// lined is an address that says where in a file, a.md:3, a.md:3,5 or
// a.md:/words/, and after it what a line of a list goes on to say.
var lined = regexp.MustCompile(
	`^(.*?)(:(?:\d+(?:,\d+)?|/.*/))(?:[:\s].*)?$`)
