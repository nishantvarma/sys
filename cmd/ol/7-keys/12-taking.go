// taking is the lens's view with its keys read as take reads them: down a
// pipe, a goroutine holds the view's own read (run), so no act asks the view
// a line, but one may ask it a key, which comes as any other (outline.Sure).
type taking struct {
	outline.View
	keys chan outline.Key
	wt   *watch.Watcher
}
