// halt ends the replay that . has under way where a key of it finds nothing,
// for what follows would fall on something else. msg says what was not found;
// a motion with nowhere to go has none, as the cursor shows it. The part said
// is no change to say again.
func (e *editor) halt(msg string) {
	if len(e.fed) > 0 && e.mode == normal {
		e.fed, e.recording, e.unkept = nil, false, true
		e.msg = "no more to repeat"
	}
	if msg != "" {
		e.msg = msg
	}
}
