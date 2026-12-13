// grow runs a shifted key, such as S-RIGHT, as the key alone with the
// anchor pinned, as v pins it (`doc/design/keys.md`). It returns false when k
// has no shift.
func (e *editor) grow(k tty.Key) bool {
	alone := strings.Replace(k.Name, "S-", "", 1)
	if alone == k.Name {
		return false
	}
	ext := e.ext
	e.ext = true
	e.mode.key(e, tty.Key{Name: alone})
	e.ext = ext
	return true
}
