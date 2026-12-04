// feed hands each message to f until the stream ends
func feed(r io.Reader, f func(in)) {
	d := json.NewDecoder(r)
	for {
		var m in
		if err := d.Decode(&m); err != nil {
			if err != io.EOF {
				log.Print(err)
			}
			return
		}
		f(m)
	}
}
