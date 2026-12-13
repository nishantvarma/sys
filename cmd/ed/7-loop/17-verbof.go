// carries are the keys that move whole lines selected as they are.
var carries = []string{"j", "k", tty.KDown, tty.KUp, tty.KPgDn, tty.KPgUp}

// verbOf is the key that keys, one said, start with, past its count.
func verbOf(keys []tty.Key) string {
	for _, k := range keys {
		if t := k.Token(); len(t) != 1 || t < "0" || t > "9" {
			return t
		}
	}
	return "0"
}
