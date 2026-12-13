// send gives the program what it reads, st's ttywrite: with echo, once
// the program turned echo on (SRM), on the screen too, its controls
// shown, and in LNM's mode each return as a return and a newline. An
// error writing is the host's to see where it reads, as the program's
// end.
func (t *Term) send(b []byte, echo bool) {
	if echo && t.mode&modeecho != 0 {
		t.write(b, true)
	}
	if t.mode&modecrlf != 0 {
		b = bytes.ReplaceAll(b, []byte("\r"), []byte("\r\n"))
	}
	t.in.Write(b)
}
