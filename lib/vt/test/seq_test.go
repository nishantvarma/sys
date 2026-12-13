//go:build linux

package vt_test

import (
	"fmt"
	"strings"
)

// What a program writes and the terminal sends back, named where a name
// says more than the bytes and is used again; a one-off stays spelt.
const (
	esc    = "\033"
	csi    = esc + "["
	osc    = esc + "]"
	ss3    = esc + "O" // starts a key in the application modes
	strEnd = esc + `\` // ST, ends a dcs or an osc

	ctrlY      = "\x19"      // the wheel up, on the other screen
	deleteLine = csi + "M"   // DL
	eraseHist  = csi + "3J"  // ED 3
	home       = csi + "H"   // CUP
	iAm        = csi + "?6c" // DA's answer, a VT102
)

// The DEC private modes, for on and off.
const (
	altScreen    = 1049
	appCursor    = 1
	autowrap     = 7
	bracketPaste = 2004
	cursorShown  = 25
	focusEvents  = 1004
	metaBit      = 1034 // Alt sets a key's eighth bit
	mouseAny     = 1003 // every move
	mouseClicks  = 1000
	mouseDrag    = 1002 // and moves with a button down
	mouseSGR     = 1006 // reports spelt in numbers
	mouseX10     = 9    // presses alone
	origin       = 6    // rows count from the region's top
	reverseVideo = 5
)

// The ANSI modes, for ansiOn and ansiOff.
const (
	insert       = 4
	keyboardLock = 2
	newLine      = 20 // Return sends a line feed too
)

// A mouse report's button, with what moves and the keys held added.
const (
	left     = 0
	right    = 2
	noButton = 3
	altHeld  = 8
	ctrlHeld = 16
	moving   = 32
	wheelUp  = 64
)

// ansiOff is RM.
func ansiOff(mode int) string { return fmt.Sprintf(csi+"%dl", mode) }

// ansiOn is SM.
func ansiOn(mode int) string { return fmt.Sprintf(csi+"%dh", mode) }

// at is CUP, the cursor to a row and column, counted from 1.
func at(row, col int) string { return fmt.Sprintf(csi+"%d;%dH", row, col) }

// atColumn is CHA, the cursor to a column of its row.
func atColumn(col int) string { return fmt.Sprintf(csi+"%dG", col) }

// atRow is CUP with the column left out, so the first.
func atRow(row int) string { return fmt.Sprintf(csi+"%dH", row) }

// backRGB is SGR 48;2, the background by its red, green and blue.
func backRGB(r, g, b uint8) string {
	return fmt.Sprintf(csi+"48;2;%d;%d;%dm", r, g, b)
}

// off is DECRST.
func off(mode int) string { return fmt.Sprintf(csi+"?%dl", mode) }

// on is DECSET.
func on(mode int) string { return fmt.Sprintf(csi+"?%dh", mode) }

// The mouse reports take cell x, y from 0, as Press does, and send it from
// 1: oldMouse as a byte each, pressed and released as mouseSGR has it, a
// move and the wheel pressed too.
func oldMouse(button, x, y int) string {
	b := []byte{byte(32 + button), byte(33 + x), byte(33 + y)}
	return csi + "M" + string(b)
}

func pressed(button, x, y int) string {
	return fmt.Sprintf(csi+"<%d;%d;%dM", button, x+1, y+1)
}

// printed is rows written one under the other, the cursor left after the
// last.
func printed(rows ...string) string { return strings.Join(rows, "\r\n") }

// region is DECSTBM, the rows that scroll.
func region(top, bottom int) string {
	return fmt.Sprintf(csi+"%d;%dr", top, bottom)
}

func released(button, x, y int) string {
	return fmt.Sprintf(csi+"<%d;%d;%dm", button, x+1, y+1)
}
