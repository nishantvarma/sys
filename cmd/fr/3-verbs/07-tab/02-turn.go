// turn turns a frame's tabs, as the words of a sentence or a press ask; what
// each means is tabs.Turn's (`lib/tabs/1-turn/06-turn.go:/func Turn/`). It
// returns what they say: a new terminal's name, or with no word the frame's
// tabs (tabs.Listed). In sys's window the words go to the window instead.
func turn(slot, pane string, words []string) (string, error) {
	if windowed() {
		return ask("tab", slot, words...)
	}
	if pane == "" {
		return "", errors.New("not in a frame")
	}
	w, err := frameOf(pane)
	if err != nil {
		return "", err
	}
	if slot == "" {
		slot, _ = fact(pane, "#{@slot}")
	}
	from := pane
	if len(words) == 0 {
		from = "" // the list is one, whoever asks
	}
	slots, panes, err := w.slotsOf(from)
	if err != nil {
		return "", err
	}
	act, err := tabs.Turn(slots, slot, words)
	if err != nil {
		return "", err
	}
	if act.Do == tabs.List {
		return tabs.Listed(slots), nil
	}
	return w.does(pane, act, panes)
}
