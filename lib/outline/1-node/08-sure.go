// Sure is whether y answers question, asked where a prompt is, by one key
// (AskKey); any other key is no, as is a view gone, which has none to give.
// What is no key pressed (Pressed) is no answer, and it asks again. A question
// too long for the line is cut before its question mark. A space parts it from
// the cursor, as every prompt has.
func Sure(v View, question string) bool {
	for {
		w, _ := v.Size()
		q, end := []rune(question), "? "
		q = q[:min(len(q), w)]
		for len(q) > 0 && tty.Width(string(q)+end) > w-1 {
			q, end = q[:len(q)-1], tty.Cut+"? "
		}
		v.AskKey(string(q) + end)
		if k, _ := v.Key(); k.Pressed() {
			return k.Name == "y"
		}
	}
}
