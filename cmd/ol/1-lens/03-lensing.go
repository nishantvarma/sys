// lensing is the lens's state. last is the lens shown before, -1 for none.
// A fixed lens was named as ol started, a tab of the frame's lens view, and
// its Tab turns the frame's tabs instead. at is the address the lens is on,
// said is cur as it last heard or said it, and row is the row a move put
// the cursor on, which may name no place. acted is the row a key of the
// lens's own acted on, whose place the cursor keeps as the tree is made
// again (took), and armed the part a key said it would act on, the diff's d
// discarding it or the object's enter running its verb, which the same key
// again takes (discarded, picked). on is whether its pane has the eye, and
// framed whether it runs in a frame's slot, where q goes back to fm. msg is
// a word shown in place of the lens's own till the next key, as ed's and
// fm's are, so that a wake does not take it away. made and drew are its last
// tree and draw, so that it redoes only what changed. t is nil down a pipe.
type lensing struct {
	curf, unsavedf, textf string
	lens, last            int
	fixed, follows        bool
	at, said, row, acted  string
	armed                 *outline.Node
	on                    bool
	msg                   string
	slot                  string
	framed                bool
	made                  made
	drew                  string
	ui                    outline.View
	t                     *tty.Term
	done                  bool
}
