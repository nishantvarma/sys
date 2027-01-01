func (p Place) String() string {
	return fmt.Sprintf("%d,%d %s", p.X, p.Y, p.Size())
}
