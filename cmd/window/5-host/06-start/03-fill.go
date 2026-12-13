// fill makes a pane of each tab of a slot, the first in the slot's place, and
// starts what runs there: a program with -s (launch), or a shell in a terminal
// of the window's own (openterm). A panel whose tabs the frame does not name
// has one, %1, as newTab names the rest.
func (s *fr) fill(sl tabs.Room) error {
	in := sl.Tabs
	if len(in) == 0 {
		in = []tabs.Room{{Name: sl.Name, Run: sl.Run}}
		if sl.Panel {
			in[0].Name = "%1"
		}
	}
	for i, tb := range in {
		p := &pane{app: newApp(nil), name: sl.Name, tab: tb.Name}
		s.tabs[sl.Name] = append(s.tabs[sl.Name], p)
		if i == 0 {
			s.panes[sl.Name] = p
			s.order = append(s.order, p)
		}
		var err error
		if tb.Run == "" {
			err = s.openterm(p, nil)
		} else {
			err = s.launch(p, tb.Run)
		}
		if err != nil {
			return err
		}
	}
	switch {
	case sl.Panel:
		s.panel = sl.Name
	case sl.Face:
		s.face = s.panes[sl.Name]
	}
	return nil
}
