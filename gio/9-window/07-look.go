// look is a run's picture, kept so that a frame makes only what is new
type look struct {
	txt    string
	fg, bg color.NRGBA
	bold   bool
	high   int
}
