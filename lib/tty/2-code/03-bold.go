// Bold, Dim and Yellow wrap s in their SGR codes.
func Bold(s string) string { return Sgr("\x1b[1m", s) }
