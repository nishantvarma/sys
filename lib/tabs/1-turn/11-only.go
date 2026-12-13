// only is the act that shows the tabs words say, all of one slot.
func only(slots []Slot, at string, words []string) (Act, error) {
	var all Act
	for i, word := range words {
		act, err := Turn(slots, at, []string{"only", word})
		if err == nil && i > 0 && act.Slot != all.Slot {
			err = fmt.Errorf("%s and %s are in two slots",
				words[0], word)
		}
		if err != nil {
			return Act{}, err
		}
		act.Tabs = append(all.Tabs, act.Tabs...)
		all = act
	}
	return all, nil
}
