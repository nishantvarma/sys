// stream is ed with its view at the other end of its input and output, a
// JSON line each way (outline.Stream): a host starts ed with pipes and
// draws it where it likes, as studio will once it hosts the slots
// (`doc/todo/04-studio/02-slots`). The output is the view's, so ed writes
// nothing else there.
func (e *editor) stream() error {
	e.ui = outline.Stream(os.Stdin, os.Stdout)
	e.loop()
	return nil
}
