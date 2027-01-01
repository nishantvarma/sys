// Seen is how a host has a run: the program there, or "" where none has run
// yet; what is said of that besides, in a word or two; whether it has the eye,
// or is in sight; and whether its group showed it before.
type Seen struct {
	Program, Says   string
	Eye, In, Before bool
}
