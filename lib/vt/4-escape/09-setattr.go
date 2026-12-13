// setattr sets the attributes runes are written with by SGR's numbers,
// each in turn, st's tsetattr.
func (t *Term) setattr(args []int) {
	a := &t.c.attr
	for i := 0; i < len(args); i++ {
		switch n := args[i]; {
		case n == 0:
			a.Attr &^= Bold | Faint | Italic | Underline | Blink |
				Reverse | Invisible | Struck
			a.Fg, a.Bg = Fore, Back
		case n == 1:
			a.Attr |= Bold
		case n == 2:
			a.Attr |= Faint
		case n == 3:
			a.Attr |= Italic
		case n == 4:
			a.Attr |= Underline
		case n == 5, n == 6: // a slow blink, a fast one
			a.Attr |= Blink
		case n == 7:
			a.Attr |= Reverse
		case n == 8:
			a.Attr |= Invisible
		case n == 9:
			a.Attr |= Struck
		case n == 22:
			a.Attr &^= Bold | Faint
		case n == 23:
			a.Attr &^= Italic
		case n == 24:
			a.Attr &^= Underline
		case n == 25:
			a.Attr &^= Blink
		case n == 27:
			a.Attr &^= Reverse
		case n == 28:
			a.Attr &^= Invisible
		case n == 29:
			a.Attr &^= Struck
		case n == 38:
			if c, ok := defcolor(args, &i); ok {
				a.Fg = c
			}
		case n == 39:
			a.Fg = Fore
		case n == 48:
			if c, ok := defcolor(args, &i); ok {
				a.Bg = c
			}
		case n == 49:
			a.Bg = Back
		case n >= 30 && n <= 37:
			a.Fg = Color(n - 30)
		case n >= 40 && n <= 47:
			a.Bg = Color(n - 40)
		case n >= 90 && n <= 97:
			a.Fg = Color(n - 90 + 8)
		case n >= 100 && n <= 107:
			a.Bg = Color(n - 100 + 8)
		}
	}
}
