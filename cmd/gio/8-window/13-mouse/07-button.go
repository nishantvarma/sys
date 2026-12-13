// button is a button as st numbers them: 1 left, 2 middle, 3 right.
func button(b pointer.Buttons) int {
	switch {
	case b.Contain(pointer.ButtonPrimary):
		return 1
	case b.Contain(pointer.ButtonTertiary):
		return 2
	case b.Contain(pointer.ButtonSecondary):
		return 3
	}
	return 0
}
