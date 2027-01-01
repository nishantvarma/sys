// reads is an error where the text of a desk that was changed would not read
// back, line by line, as it was meant, or could not be laid.
func (d *Desk) reads() error {
	back, err := Read(d.String(), d.shared.String())
	if err == nil {
		_, err = back.Lay(999, 999)
	}
	if err != nil {
		return fmt.Errorf("the text would say %w", err)
	}
	says := func(l *Line) any {
		return [...]string{l.in, l.Name, l.Mark, fmt.Sprint(l.At),
			l.Shape, l.Text}
	}
	for i, l := range d.all {
		if says(l) != says(back.all[i]) {
			return fmt.Errorf("%q would be read as another", l)
		}
	}
	return nil
}
