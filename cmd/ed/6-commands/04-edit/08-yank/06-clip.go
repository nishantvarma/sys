// clip puts reg on X's clipboard, through the view.
func (e *editor) clip() {
	if err := e.ui.Copy(tty.Clipboard, string(e.reg)); err != nil {
		e.msg = "not on the clipboard: " + err.Error()
	}
}
