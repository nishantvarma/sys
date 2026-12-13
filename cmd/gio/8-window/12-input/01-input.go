// input does what came in since the last frame. ` is the frame's prefix: the
// text typed after it says what to do (chorded), a second ` types one, an
// arrow goes to the pane that way (toward), Tab to the terminal shown before
// (last), and any other key gives the prefix up. Other keys go to a program as
// tty names them (keyName), ctrl-c as tty's INT, and ctrl-v pastes. To a
// terminal they go as vt names them (typed), clearing its mark, and, as in
// st, ctrl-shift-v pastes and ctrl-shift-c copies what is marked (marks).
func (v *window) input(gtx layout.Context) {
	all := key.ModCtrl | key.ModShift | key.ModAlt
	filters := []event.Filter{
		key.FocusFilter{Target: &v.tag},
		transfer.TargetFilter{
			Target: &v.tag,
			Type:   "application/text",
		},
		pointer.Filter{Target: &v.tag,
			Kinds: pointer.Press | pointer.Drag | pointer.Release |
				pointer.Move | pointer.Scroll,
			ScrollY: pointer.ScrollRange{Min: -1 << 30,
				Max: 1 << 30}},
		key.Filter{Focus: &v.tag, Optional: all},
		key.Filter{Focus: &v.tag, Name: key.NameTab, Optional: all},
	}
	for {
		e, ok := gtx.Event(filters...)
		if !ok {
			return
		}
		p := v.s.order[v.s.eye]
		switch e := e.(type) {
		case key.FocusEvent:
			v.away, v.struck = !e.Focus, gtx.Now
		case key.EditEvent:
			v.struck, v.took = gtx.Now, nil
			for _, r := range e.Text {
				tick, was := r == '`', v.chord
				v.chord = tick && !was && !v.help
				switch {
				case v.chord: // the prefix: the next says what
				case v.help:
					v.help = false
				case was && !tick:
					v.chorded(r)
				case p.term != nil:
					p.mark = nil
					p.term.Scroll(-p.term.Back())
					p.term.Type(r, 0)
				case unicode.IsPrint(r):
					p.pressed(string(r))
				}
			}
		case key.Event:
			v.struck = gtx.Now
			ctrl := e.Modifiers.Contain(key.ModCtrl)
			switch {
			case e.State != key.Press:
				continue
			case e.Name == key.NameCtrl, e.Name == key.NameShift,
				e.Name == key.NameAlt, e.Name == key.NameSuper:
				// held for the key to come, and none itself
				continue
			case v.chord && ways[e.Name] != image.Point{}:
				v.chord = false
				v.toward(ways[e.Name])
			case v.chord && e.Name == key.NameTab:
				v.chord = false
				v.s.last()
			case (v.chord || v.help) && keyName(e) != "":
				v.chord, v.help = false, false
			case e.Name == key.NameF11:
				v.asks("toggle,fullscreen")
			case e.Name == key.NameF1:
				v.s.zoomed = !v.s.zoomed
			case e.Name == key.NameF12:
				v.s.hide(!v.s.hidden)
			case p.term != nil && ctrl && e.Name == "V" &&
				e.Modifiers.Contain(key.ModShift):
				gtx.Execute(clipboard.ReadCmd{Tag: &v.tag})
			case p.term != nil && ctrl && e.Name == "C" &&
				e.Modifiers.Contain(key.ModShift):
				v.clip = marks(p.term, p.mark)
			case p.term != nil:
				p.mark = nil
				typed(p.term, e)
			case ctrl && e.Name == "C":
				p.pressed(tty.KInt)
			case ctrl && e.Name == "V":
				gtx.Execute(clipboard.ReadCmd{Tag: &v.tag})
			default:
				p.pressed(keyName(e))
			}
			v.took = nil
		case transfer.DataEvent:
			paste(p, e)
		case pointer.Event:
			v.pointed(e)
		}
	}
}
