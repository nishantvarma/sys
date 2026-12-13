// closes is the tmux command that has fr close a pane as it ends (closeVerb),
// for a hook.
func (w window) closes() (string, error) {
	self, err := os.Executable()
	return fmt.Sprintf("run-shell -b \"'%s' close %s #{hook_pane}\"", self,
		w.id), err
}
