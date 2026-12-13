// named is do to the tab by that name, in any slot.
func named(slots []Slot, do Do, name string) (Act, error) {
	for _, s := range slots {
		for i, t := range s.Tabs {
			if t.Name == name {
				return s.on(do, i)
			}
		}
	}
	return Act{}, fmt.Errorf("no tab %s", name)
}
