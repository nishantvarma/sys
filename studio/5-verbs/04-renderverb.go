// renderVerb writes a note's render as a page, `design/arch`'s say, on the
// skeleton, `medium/page.html`, or the one given: the tree the lens's
// render makes of it (rendered), seen as the lens sees it, nothing held
// unsaved, and drawn by its kind, as the terminal and gio's window draw
// it: a picture as its parts and messages (picturePage), a doc as its
// parts set for the eye (docPage). An error in the note says its line.
func renderVerb(args []string) error {
	if len(args) < 1 || len(args) > 2 {
		return errors.New("usage: studio render note [page.html]")
	}
	note, skel := args[0], ""
	if len(args) > 1 {
		skel = args[1]
	}
	at, err := filepath.Abs(note)
	if err != nil {
		return err
	}
	th := (&lensing{}).see(at)
	root, _, err := rendered(th)
	if err != nil {
		return err
	}
	tpl, err := skeleton(skel)
	if err != nil {
		return err
	}
	if root.Kind != "picture" {
		fmt.Print(docPage(root, tpl, note, string(th.text)))
		return nil
	}
	f, err := picture.New(root.Kids)
	if err != nil {
		return err
	}
	fmt.Print(picturePage(f, tpl, note, string(th.text)))
	return nil
}
