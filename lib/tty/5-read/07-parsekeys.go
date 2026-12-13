// parseKeys decodes the keys in b, and hands back a sequence it holds
// unfinished. With backH, backspace is ^H, and ^? is ctrl and backspace
// (erases).
func parseKeys(b []byte, backH bool) ([]Key, []byte) {
	var ks []Key
	for i := 0; i < len(b); {
		c := b[i]
		switch {
		case c == 0x1b:
			k, n := escKeys(b[i:])
			if n == 0 {
				return ks, b[i:] // held: not all here yet
			}
			ks = append(ks, k...)
			i += n
		case c == '\r' || c == '\n':
			ks = append(ks, Key{Name: KEnter})
			i++
		case c == '\t':
			ks = append(ks, Key{Name: KTab})
			i++
		case c == 0x7f || c == 0x08:
			name := KBack
			if (c == 0x08) != backH {
				name = "C-" + KBack
			}
			ks = append(ks, Key{Name: name})
			i++
		case c == 0x03:
			ks = append(ks, Key{Name: KInt})
			i++
		case c >= 0x01 && c <= 0x1a:
			name := "C-" + string(rune('a'+c-1))
			ks = append(ks, Key{Name: name})
			i++
		case c < 0x20:
			i++ // ignore other control bytes
		default:
			if c >= 0x80 && !utf8.FullRune(b[i:]) {
				return ks, b[i:]
			}
			r, sz := utf8.DecodeRune(b[i:])
			ks = append(ks, Key{Rune: r})
			i += sz
		}
	}
	return ks, nil
}
