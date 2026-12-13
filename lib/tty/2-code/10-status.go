// Status is msg painted on row h, with the cursor shown or hidden as
// cursor says.
func Status(h int, msg string, cursor bool) string {
	cur := Civis
	if cursor {
		cur = Cnorm
	}
	return Goto(h, 1) + ClrEol + cur + msg
}
