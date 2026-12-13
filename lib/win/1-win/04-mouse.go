// Mouse is the pointer as it stands: a press is a button that was not down in
// the last one, and a notch of the wheel is a press and a release.
type Mouse struct {
	Held
	At      image.Point
	Buttons int           // 1 left, 2 middle, 4 right, 8 wheel up, 16 down
	Time    time.Duration // to tell a double click, from any start
}
