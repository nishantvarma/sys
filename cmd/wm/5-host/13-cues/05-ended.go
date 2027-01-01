// ended is of a command that ended while the eye was elsewhere, till the eye
// goes there or another begins: of one that ended well, or of any other.
func ended(well bool) func(*program) string {
	return func(p *program) string {
		is := p.did
		if is == nil || is.runs || is.seen || well != (is.exit == 0) {
			return ""
		}
		return "ended " + strconv.Itoa(is.exit)
	}
}
