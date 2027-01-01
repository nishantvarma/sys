// command is what a shell runs, or ran last, as it says itself (told).
type command struct {
	runs bool
	exit int
	seen bool // the eye was there as it ended, or has been since
}
