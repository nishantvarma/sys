// text as the terminal draws it: freetype, hinted slightly, smoothed by the
// screen's red, green and blue parts (hintslight, rgba rgb, as this system
// asks). Gio draws only grayscale, so a run is made here as an opaque image,
// its ground blended in, and gio shows it pixel for pixel. This holds for an
// unrotated RGB panel at scale 1. One font, and for a rune it lacks the
// one fontconfig finds, as st falls back (font); no shaping: a grid of one
// rune a column

type bitmap struct {
	left, top  int
	wide, high int     // in pixels
	cover      []uint8 // three a pixel: red, green, blue
}
