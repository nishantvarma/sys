// Package win is a window as the program in it knows it: a picture to show,
// with slots in it for the windows of other programs, the keys and the mouse
// that come in, and the little that a desktop is asked for. Only plain data
// crosses, and no call waits for an answer: what comes back is an event, but
// for a slot's number, which is at hand. lib/x11 opens one on X, and a test
// has one in memory.
package win

import (
	"image"
	"time"
)

<<others>>
