// grow does a key with shift held, S-RIGHT or C-S-HOME, as the key alone
// with the anchor pinned, as v pins it: a motion moves the head and grows
// or shrinks the selection, for this one key, a plain editor's shift
// (`design/keys`). false: k has no shift.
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
