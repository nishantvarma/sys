// Ask is a thing that a window can ask for, numbered as X has the first three.
type Ask int

const (
	Back Ask = iota // its own place again
	Full            // the whole screen
	Turn            // the one of these two that it has not
	Look            // a look at it, as a bell does
)
