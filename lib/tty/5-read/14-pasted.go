// pasted cuts a bracketed paste's body off at its closing marker and
// returns it as one key, with the bytes it took. ok is false until that
// marker arrives.
func pasted(b []byte) (Key, int, bool) {
	e := bytes.Index(b, []byte(pasteEnd))
	if e < 0 {
		return Key{}, 0, false
	}
	return pasteKey(b[:e]), e + len(pasteEnd), true
}
