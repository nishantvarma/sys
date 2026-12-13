const (
	escstart esc = 1 << iota
	esccsi
	escstr // DCS, OSC, PM or APC
	escaltcharset
	escstrend // a string's end came
	esctest
	escutf8
)
