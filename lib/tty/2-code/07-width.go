// Width is the columns s takes on screen: an escape sequence takes none,
// a wide rune two. A rune's width is glibc's wcwidth's, which st and `lib/vt`
// take, in any locale: an East Asian rune of ambiguous width takes one,
// which runewidth's default, read from the locale, makes two in ja, ko or zh.
func Width(s string) int {
	wcwidth := runewidth.Condition{StrictEmojiNeutral: true}
	n := 0
	for i := 0; i < len(s); {
		if j := esc(s, i); j > i {
			i = j
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		n += wcwidth.RuneWidth(r)
		i += size
	}
	return n
}
