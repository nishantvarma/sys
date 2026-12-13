// A byte on the self-pipe says why ReadKey woke: the terminal resized,
// or a Wake, which leaves the screen as it was.
const (
	resized = 0
	woken   = 1
)
