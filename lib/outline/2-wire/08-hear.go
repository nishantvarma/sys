// Hear gives f each message that comes on r, and returns at its end, or with
// the error that ended it.
func Hear(r io.Reader, f func(Msg)) error {
	for d := json.NewDecoder(r); ; {
		var m Msg
		if err := d.Decode(&m); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}
		f(m)
	}
}
