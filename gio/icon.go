// the window's icon, sys's own look: rows of a list, the cursor's lit with
// its edge. Here it is a picture, a grid of runes, a pixel each in its
// colour. X11 holds it on the window itself (x11.go); GNOME shows a
// window's icon only by the desktop entry that names its class, which
// gio/build writes, with this picture in a file beside the window
// (window -icon).
package main

import (
	"image"
	"image/png"
	"io"

	"sys/tty"
)

// icon is the picture, a rune a pixel in its colour (inks)
var icon = []string{
	"................",
	"................",
	"..::::::::......",
	"................",
	"..::::::::::::..",
	"................",
	"||==============",
	"||==##########==",
	"||==============",
	"................",
	"..::::::::::....",
	"................",
	"..::::::........",
	"................",
	"................",
	"................",
}

// inks are the icon's colours: the window's ground, a row's words, and
// the cursor's edge, its row and its name, as the views draw them
var inks = map[rune]string{
	'.': groundHex, ':': tty.Soft,
	'|': tty.Accent, '=': tty.Bar, '#': tty.Fore,
}

// drawn is the icon side pixels a side, each of its pixels grown square,
// so that none is blurred
func drawn(side int) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, side, side))
	grown := side / len(icon)
	for y := range side {
		row := []rune(icon[y/grown])
		for x := range side {
			m.SetNRGBA(x, y, hex(inks[row[x/grown]]))
		}
	}
	return m
}

// writeicon writes the icon as a PNG, 128 pixels a side, as a desktop's
// entry takes one
func writeicon(w io.Writer) error {
	return png.Encode(w, drawn(128))
}
