func (b *box) title() string {
	if b.note == "" {
		return b.label
	}
	return b.label + "  " + b.note
}
