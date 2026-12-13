// Text is drawn as the terminal draws it: freetype renders each glyph lightly
// hinted, with the screen's red, green and blue parts smoothed (hintslight and
// rgba rgb). Gio draws only grayscale, so a run is made here as an opaque
// image, its ground blended in, and gio shows it pixel for pixel. That holds
// only for an unrotated RGB panel at scale 1. A line or a block is no font's,
// but drawn to the cell's edges (tile). A rune the font lacks comes from
// the font fontconfig finds for it (font); an emoji's may be a colour font's,
// a picture. There is no shaping: a rune fills one column of a grid, or two
// when wide, as an emoji is, the second a blank the strip puts after it.

// bitmap is a glyph as freetype renders it, left and top from the pen: ink,
// which takes the text's colour, or a picture, in its own.
type bitmap struct {
	left, top  int
	wide, high int         // in pixels
	cover      []uint8     // ink: three per pixel, red, green and blue
	picture    *image.RGBA // a colour glyph's pixels; nil for ink
}
