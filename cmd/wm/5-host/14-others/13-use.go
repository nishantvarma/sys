// use has a window be the one that was used last (keyed).
func (s *host) use(o *other) {
	s.others = append(slices.DeleteFunc(s.others,
		func(k *other) bool { return k == o }), o)
}
