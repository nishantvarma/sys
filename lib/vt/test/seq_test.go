//go:build linux

package vt_test

import (
	"fmt"
	"strings"

	. "sys/lib/char"
)

// What a program writes, each named by what it does, so that a row reads in
// words, and what the terminal sends back that is used again.
const (
	esc    = "\033"
	csi    = esc + "["
	osc    = esc + "]"
	ss3    = esc + "O" // starts a key in the application modes
	strEnd = esc + `\` // ST, ends a dcs or an osc

	bell      = "\a"
	backspace = "\b"
	ctrlY     = "\x19" // the wheel up, on the other screen

	alignment     = esc + "#8" // DECALN
	ascii         = esc + "(B"
	askKittyKeys  = csi + "?u"
	clearTabs     = csi + "3g"  // TBC 3
	deleteLine    = csi + "M"   // DL
	eraseAbove    = csi + "1J"  // ED 1
	eraseHist     = csi + "3J"  // ED 3
	eraseLeft     = csi + "1K"  // EL 1
	eraseRight    = csi + "K"   // EL
	eraseScreen   = csi + "2J"  // ED 2
	home          = csi + "H"   // CUP
	iAm           = csi + "?6c" // DA's answer, a VT102
	index         = esc + "D"   // IND
	insertLine    = csi + "L"   // IL
	lineDrawing   = esc + "(0"
	reset         = esc + "c"  // RIS
	restoreCursor = csi + "u"  // SCORC
	reverseIndex  = esc + "M"  // RI
	saveCursor    = csi + "s"  // SCOSC
	saveModes     = csi + "?s" // XTSAVE
	scrollUp      = csi + "S"  // SU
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

// cursorShape is DECSCUSR.
func cursorShape(n int) string { return fmt.Sprintf(csi+"%d q", n) }

// deleteCells is DCH, n cells from the cursor.
func deleteCells(n int) string { return fmt.Sprintf(csi+"%dP", n) }

// eraseCells is ECH, n cells from the cursor.
func eraseCells(n int) string { return fmt.Sprintf(csi+"%dX", n) }

// insertCells is ICH, n blanks at the cursor.
func insertCells(n int) string { return fmt.Sprintf(csi+"%d@", n) }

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
func printed(rows ...string) string { return strings.Join(rows, CRLF) }

// region is DECSTBM, the rows that scroll.
func region(top, bottom int) string {
	return fmt.Sprintf(csi+"%d;%dr", top, bottom)
}

// repeat is REP, the last rune n times more.
func repeat(n int) string { return fmt.Sprintf(csi+"%db", n) }

func released(button, x, y int) string {
	return fmt.Sprintf(csi+"<%d;%d;%dm", button, x+1, y+1)
}

// sgr is SGR, what the runes after it are written with.
func sgr(codes string) string { return csi + codes + "m" }

// title is the window's and its icon's, ended by a BEL.
func title(s string) string { return osc + "0;" + s + bell }
