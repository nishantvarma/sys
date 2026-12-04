// the window's icon, sys's own look: rows of a list, the cursor's lit with
// its edge. Here it is a picture, a grid of runes, a pixel each in its
// colour. X11 holds it on the window itself (8-x11); GNOME shows a
// window's icon only by the desktop entry that names its class, which
// gio/build writes, with this picture in a file beside the window
// (window -icon).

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
