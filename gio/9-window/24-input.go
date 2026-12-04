// input does what came in since the last frame: f11 turns full screen
// (fullscreen), f1 shows the slot with the eye alone, over the frame,
// or the frame again, as tmux's zoom does a pane, and f12 hides the panel
// or shows it, as ` t does; ` is the frame's prefix, the
// text typed after it saying what to do (chorded), a second ` typing one
// to the pane, an arrow after it the pane that way (toward), Tab the
// terminal shown before (last), and any other key giving it up, as it
// puts away the keys ` ? shows; a key goes as tty names it (keyName),
// ctrl-c as tty's INT; ctrl-v pastes, and the mouse is as in any pane
// (pointed). To a terminal a key goes as vt names it (typed), but the
// window's own, and ctrl-shift-v pastes, as in st
func (v *window) input(gtx layout.Context) {
	cw, h := v.text.cell, gtx.Dp(cellH)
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
		case key.EditEvent:
			for _, r := range e.Text {
				tick, was := r == '`', v.chord
				v.chord = tick && !was && !v.help && v.frame
				switch {
				case v.chord: // the prefix: the next says what
				case v.help:
					v.help = false
				case was && !tick:
					v.chorded(r)
				case p.term != nil:
					p.term.Scroll(-p.term.Back())
					p.term.Type(r, 0)
				case unicode.IsPrint(r):
					p.pressed(string(r))
				}
			}
		case key.Event:
			ctrl := e.Modifiers.Contain(key.ModCtrl)
			switch {
			case e.State != key.Press:
			case v.chord && ways[e.Name] != image.Point{}:
				v.chord = false
				v.toward(ways[e.Name])
			case v.chord && e.Name == key.NameTab:
				v.chord = false
				v.s.last()
			case (v.chord || v.help) && keyName(e) != "":
				v.chord, v.help = false, false
			case e.Name == key.NameF11:
				v.fullscreen()
			case e.Name == key.NameF1 && v.frame:
				v.s.zoomed = !v.s.zoomed
			case e.Name == key.NameF12 && v.frame:
				v.s.hide(!v.s.hidden)
			case p.term != nil && ctrl && e.Name == "V" &&
				e.Modifiers.Contain(key.ModShift):
				gtx.Execute(clipboard.ReadCmd{Tag: &v.tag})
			case p.term != nil:
				typed(p.term, e)
			case ctrl && e.Name == "C":
				p.pressed(tty.KInt)
			case ctrl && e.Name == "V":
				gtx.Execute(clipboard.ReadCmd{Tag: &v.tag})
			default:
				p.pressed(keyName(e))
			}
		case transfer.DataEvent:
			paste(p, e)
		case pointer.Event:
			v.pointed(e, cw, h)
		}
	}
}
