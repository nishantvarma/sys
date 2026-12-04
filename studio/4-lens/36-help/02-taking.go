// taking is a view whose keys come as the lens takes them (take): what
// outline.Help reads the lens's view by, for down a pipe a goroutine
// holds the view's own read (run).
type taking struct {
	outline.View
	keys chan keyed
	wt   *watch.Watcher
}
