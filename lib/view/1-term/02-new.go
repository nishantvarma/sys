// New is the view on the whole of t; home is the folder the top line says as
// ~.
func New(t *tty.Term, home string) *Term {
	return &Term{t: t, home: home}
}
