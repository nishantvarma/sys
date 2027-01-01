// word does a word of fr that changes the text, as Do has it, and says what it
// moved. The eye goes to what shows then, but with close and show it stays.
func (s *host) word(word, name string, from desk.Run) (string, error) {
	at, err := s.edit(func(d *desk.Desk) (desk.Run, error) {
		return d.Do(word, name, from)
	})
	if err != nil {
		return "", err
	}
	s.raise(at)
	if word != "close" && word != "show" {
		s.front(s.on(at))
	}
	return s.desk.Moved(word, at), nil
}
