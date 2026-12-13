// csiparse reads the sequence's numbers and its mode, st's csiparse: a
// number left out is 0, and the numbers are parted by semicolons, or by
// colons once a colon comes.
func (t *Term) csiparse() {
	c := &t.csi
	p := c.buf
	c.narg = 0
	if len(p) > 0 && p[0] == '?' {
		c.priv = true
		p = p[1:]
	}
	sep := byte(';')
	for len(p) > 0 {
		v, n := strtol(p)
		c.arg[c.narg] = v
		c.narg++
		p = p[n:]
		if sep == ';' && len(p) > 0 && p[0] == ':' {
			sep = ':'
		}
		if len(p) == 0 || p[0] != sep || c.narg == escargsiz {
			break
		}
		p = p[1:]
	}
	if len(p) > 0 {
		c.mode[0] = p[0]
	}
	if len(p) > 1 {
		c.mode[1] = p[1]
	}
}
