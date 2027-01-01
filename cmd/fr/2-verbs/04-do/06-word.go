// word does a word on the desk, as the window does it
// (`cmd/wm/5-host/11-ask/02-does.go`), and returns what it says.
func (h *host) word(a asked) (said string, err error) {
	name, from := strings.Join(a.args, " "), h.from(a)
	var at desk.Run
	switch a.word {
	case "add":
		r := h.desk.Add(desk.Quoted(a.args...), from)
		h.starts(r, a.dir, nil)
		said = "%" + h.desk.Called(r)
	case "hand":
		return "", h.hand(name)
	case "names":
		if err = h.pour(at); err == nil {
			h, err = hostOf(h.id, h.desk)
		}
		if err != nil {
			return "", err
		}
		return h.names(), nil
	case "press":
		at, err = h.press(name, from, a)
	case "read":
		p, err := h.named(name, from)
		if err != nil {
			return "", err
		}
		return tmux("capture-pane", "-p", "-J", "-S", "-", "-t", p.id)
	case "type":
		return "", h.types(a.args, from)
	case "what": // no window of another program is in a pane
		return "", nil
	default:
		at, err = h.does(a.word, name, from)
	}
	if err == nil {
		said += h.desk.Moved(a.word, at)
		err = h.pour(at)
	}
	return said, err
}
