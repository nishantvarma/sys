// csiFinal is whether c ends a CSI sequence, ESC [ and its parameters.
func csiFinal(c byte) bool { return c >= 0x40 && c <= 0x7e }
