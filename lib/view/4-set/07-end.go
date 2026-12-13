// end adds a line of part id as set text, whose words a click names (word).
func (t *setter) end(k *ink, id string) {
	k.clip(t.w).pad(t.w, "")
	t.out = append(t.out, line{ink: k, spots: []spot{{x: 0, id: id}},
		set: true})
}
