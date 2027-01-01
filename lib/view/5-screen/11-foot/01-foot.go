// foot is the bottom line, w wide: the program's word, and at the right the
// program's state, faint, with what / searched for, then where the cursor is,
// 12/34. Short of room the word is cut, for the state says what holds now.
func (v *Term) foot(word string, w int) *ink {
	right, state := &ink{}, v.state
	if v.pat != "" {
		state = append(slices.Clone(state), "/"+v.pat)
	}
	if s := printable(strings.Join(state, " ")); s != "" {
		right.add(s, look.Faint, "", false)
	}
	if p := v.pos(); p != "" {
		if right.w > 0 {
			right.add("  ", "", "", false)
		}
		right.add(p, look.Soft, "", false)
	}
	k := (&ink{}).add(" "+printable(word), look.Fore, "", false)
	k.clip(max(0, w-right.w-2)).pad(w-right.w-1, "")
	return k.put(right.runs...).clip(w).pad(w, "")
}
