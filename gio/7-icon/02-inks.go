// inks are the icon's colours: the window's ground, a row's words, and
// the cursor's edge, its row and its name, as the views draw them
var inks = map[rune]string{
	'.': palette.Back, ':': palette.Soft,
	'|': palette.Accent, '=': palette.Bar, '#': palette.Fore,
}
