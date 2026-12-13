// Sgr wraps s in an SGR code and a reset.
func Sgr(code, s string) string { return code + s + Sgr0 }
