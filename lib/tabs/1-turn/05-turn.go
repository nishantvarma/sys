// Turn is what words ask of a frame's slots, said in the slot named at:
//	no word     the frame's tabs, listed
//	next, prev  the tab after or before the one shown, round
//	last        the one in its place before it, as Tab asks, or with none
//	            the next
//	1, 2, …     the tab at that place, from 1, as a tab line counts them
//	close       the one shown, or the one the number or the name after it
//	            says, but a slot's only tab stays, for it is the slot
//	new         a terminal running the words after it
//	start       the same, out of sight: show, join or its name brings it
//	split       a terminal as new's, beside the one shown
//	stack       a terminal as new's, under the one shown
//	join        the tab the number or the name after it says, with the
//	            one its slot shows, and the eye stays where it is
//	break       the one shown, alone again, or the one the number or the
//	            name after it says
//	show        the tab the number or the name after it says, and the eye
//	            stays where it is
//	a name      the tab by that name, in any slot, and the eye goes there
//
// A slot shows tabs together by split, stack and join. Of tabs shown
// together, the one shown is the one in the slot's place (Slot), and one
// that ends leaves the rest its room. A hidden slot shows again the tab it
// hid, whatever turns it but a number or a name, which name a tab. A word
// more than these take is refused.
func Turn(slots []Slot, at string, words []string) (Act, error) {
	if len(words) == 0 {
		return Act{Do: List}, nil
	}
	word, do := words[0], Show
	asked := map[string]Do{"break": Break, "close": Close, "join": Join,
		"new": New, "show": Bring, "split": Split, "stack": Stack,
		"start": Start}[word]
	switch word {
	case "new", "split", "stack", "start":
		return Act{Do: asked, Run: words[1:]}, nil
	case "join", "show":
		if len(words) == 1 {
			return Act{}, fmt.Errorf("%s: name the tab", word)
		}
	}
	if asked != None && len(words) > 1 {
		words = words[1:]
		word, do = words[0], asked
	}
	if len(words) > 1 {
		return Act{}, fmt.Errorf("a word too many: %s", words[1])
	}
	n, err := strconv.Atoi(word)
	place, slot := err == nil, at
	if !place && (do != Show || !slices.Contains([]string{"next",
		"prev", "last", "close", "break"}, word)) {
		i := slices.IndexFunc(slots, func(s Slot) bool {
			return slices.Contains(s.Tabs, word)
		})
		if i < 0 {
			return Act{}, fmt.Errorf("no tab %s", word)
		}
		// a name is the place it stands at
		slot, n, place = slots[i].Name, slices.Index(slots[i].Tabs,
			word)+1, true
	}
	i := slices.IndexFunc(slots, func(s Slot) bool {
		return s.Name == slot
	})
	if i < 0 {
		return Act{}, errors.New("not in a frame's slot: name the tab")
	}
	s := slots[i]
	switch {
	case place && (n < 1 || n > len(s.Tabs)):
		return Act{}, fmt.Errorf("no tab %d of %s: it has %d", n,
			s.Name, len(s.Tabs))
	case place && do == Close && len(s.Tabs) < 2:
		return Act{}, keeps(s.Name)
	case place:
		return Act{Do: do, Slot: s.Name, Tab: n - 1}, nil
	case len(s.Tabs) == 0:
		return Act{}, nil
	case s.Hidden:
		return Act{Do: Show, Slot: s.Name, Tab: s.Shown}, nil
	case word == "close" && len(s.Tabs) < 2:
		return Act{}, keeps(s.Name)
	case word == "close":
		return Act{Do: Close, Slot: s.Name, Tab: s.Shown}, nil
	case len(s.Tabs) < 2:
		return Act{}, nil // one tab: nothing to turn to
	case word == "break":
		return Act{Do: Break, Slot: s.Name, Tab: s.Shown}, nil
	case word == "last" && s.Last >= 0 && s.Last < len(s.Tabs) &&
		s.Last != s.Shown:
		return Act{Do: Show, Slot: s.Name, Tab: s.Last}, nil
	}
	d := 1
	if word == "prev" {
		d = len(s.Tabs) - 1
	}
	next := (s.Shown + d) % len(s.Tabs)
	return Act{Do: Show, Slot: s.Name, Tab: next}, nil
}
