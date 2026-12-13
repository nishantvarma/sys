// fore and back are the terminal's own text and ground, vt.Fore and vt.Back.
// st keeps them apart from the 16 colours, so a program's colour 0 or 15 is
// never the terminal's own.
var fore, back = parts(palette.Fore), parts(palette.Back)
