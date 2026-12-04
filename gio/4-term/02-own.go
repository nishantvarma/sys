// fore and back are the terminal's own two, its text and its ground,
// vt.Fore and vt.Back: the palette's Fore and Back, apart from its 16, as
// st keeps them, so that a program's colour 0 or 15 is never its own
var fore, back = parts(palette.Fore), parts(palette.Back)
