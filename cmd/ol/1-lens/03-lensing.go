// lensing is the lens's state. last is the lens shown before, -1 for none. A
// fixed lens was named as ol started, as a desk's view has them, and its Tab
// shows what its group showed before instead (turn). at is the address it is
// on, said is cur as it last heard or said it, and row is the row a move
// put the cursor on, which may name no place. acted is the row a key of the
// lens's own acted on, whose place the cursor keeps as the tree is made again
// (took). on is whether it has the eye, and name the desk's name that it runs
// as, empty for none. msg is a word shown in place of the lens's own till the
// next key, as ed's and fm's are, so that a wake does not take it away. made
// and drew are its last tree and draw, so that it redoes only what changed,
// and still is whether the last key was a move, or a wake with nothing new,
// which remakes no tree (tree). t is nil down a pipe.
type lensing struct {
	win, curf, prevf     string
	lens, last           int
	fixed, follows       bool
	at, said, row, acted string
	on                   bool
	msg                  string
	name                 string
	made                 made
	still                bool
	drew                 string
	watcher              *watch.Watcher
	ui                   tree.View
	t                    *tty.Term
	done                 bool
}
