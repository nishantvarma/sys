func held(state C.uint) win.Held {
	return win.Held{Shift: state&C.ShiftMask != 0,
		Ctrl: state&C.ControlMask != 0, Alt: state&C.Mod1Mask != 0}
}
