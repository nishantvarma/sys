// escKeys decodes what starts at an escape, b[0]: the keys it makes and
// the bytes they take; 0 bytes when it is not all here yet, to be held.
// Esc alone, or before a byte no sequence starts with, is Esc. ESC O is
// SS3 only before a terminal's own letter, an arrow, home, end or F1-F4
// in application mode; before any other it is Esc then O, as vi types
// them. ESC [ M is an X10 mouse report: each of the three bytes after it
// is 32 past its value, and a button of 3 is a release. Any other ESC [
// is a CSI sequence, a bracketed paste among them.
func escKeys(b []byte) ([]Key, int) {
	switch {
	case len(b) < 2:
		return []Key{{Name: KEsc}}, 1
	case b[1] == 'O':
		if len(b) < 3 {
			return nil, 0 // flushRest hands it back as two keys
		}
		if strings.IndexByte("ABCDHFPQRS", b[2]) < 0 {
			return []Key{{Name: KEsc}}, 1
		}
		if k, ok := csiKey("", b[2]); ok {
			return []Key{k}, 3
		}
		return nil, 3
	case b[1] == '[' && len(b) > 2 && b[2] == 'M':
		if len(b) < 6 {
			return nil, 0
		}
		bt := int(b[3]) - 32
		x, y := int(b[4])-32, int(b[5])-32
		return []Key{mouseKey(bt, x, y, bt&3 == 3)}, 6
	case b[1] == '[':
		j := 2
		for j < len(b) && !csiFinal(b[j]) {
			j++
		}
		if j >= len(b) {
			return nil, 0
		}
		params := string(b[2:j])
		if params == "200" && b[j] == '~' {
			k, n, ok := pasted(b[j+1:])
			if !ok {
				return nil, 0
			}
			return []Key{k}, j + 1 + n
		}
		if k, ok := csiKey(params, b[j]); ok {
			return []Key{k}, j + 1
		}
		return nil, j + 1
	}
	return []Key{{Name: KEsc}}, 1
}
