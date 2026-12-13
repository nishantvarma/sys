// Turn is what words ask of a frame's slots, said in the slot named at:
//
//	no word     the frame's tabs, listed
//	next, prev  the tab after or before the one shown, round
//	last        the one in its place before it, as Tab asks, or with none
//	            the next
//	1, 2, …     the tab at that place, from 1, as a tab line counts them
//	a name      the tab by that name, in any slot, and the eye goes there
//
//	show        the tab the number or the name after it says, and the eye
//	            stays where it is
//	only        the one shown, alone, or just those that the numbers or the
//	            names after it say
//	close       the one shown, or the one the number or the name after it
//	            says, but a slot's only tab stays, for it is the slot
//
//	new         a terminal running the words after it
//	split       the same, beside those shown
//	stack       the same, under those shown
//	start       the same, out of sight: show, only or its name brings it
//
// A slot shows one tab, or those that only, split and stack put together, till
// it is asked for one out of sight, which it shows alone. Of tabs shown
// together, the one shown is the one in the slot's place (Slot), and one that
// ends leaves the rest its room. A hidden slot shows again the tab it hid,
// whatever turns it but a number or a name, which name a tab. A word more than
// these take is refused.
func Turn(slots []Slot, at string, words []string) (Act, error) {
	if len(words) == 0 {
		return Act{Do: List}, nil
	}
	word, rest := words[0], words[1:]
	do, ok := asks[word]
	tab := !ok // whether word says a tab
	switch {
	case tab:
		do = Go
	case do == New, do == Split, do == Stack, do == Start:
		return Act{Do: do, Run: rest}, nil
	case do == Only && len(rest) > 1:
		return only(slots, at, rest)
	case do != Go && len(rest) > 0:
		word, rest, tab = rest[0], rest[1:], true
	case do == Show:
		return Act{}, fmt.Errorf("%s: name the tab", word)
	}
	if len(rest) > 0 {
		return Act{}, fmt.Errorf("a word too many: %s", rest[0])
	}
	n, err := strconv.Atoi(word)
	if tab && err != nil {
		return named(slots, do, word)
	}
	i := slices.IndexFunc(slots, func(s Slot) bool { return s.Name == at })
	switch {
	case i < 0:
		return Act{}, errors.New("not in a frame's slot: name the tab")
	case tab:
		return slots[i].on(do, n-1)
	}
	return slots[i].turned(do, word)
}
