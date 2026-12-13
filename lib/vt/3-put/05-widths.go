// widths is how many cells a rune takes, as glibc's wcwidth, which st
// uses, gives it in any locale: an East Asian rune of ambiguous width
// takes one, which runewidth's default, read from the host's locale,
// makes two in a ja, ko or zh locale.
var widths = &runewidth.Condition{StrictEmojiNeutral: true}
