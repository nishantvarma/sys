// pasteKey is a paste body as a key. A clipboard's CR line endings become
// the '\n' the buffer speaks.
func pasteKey(b []byte) Key {
	s := strings.ReplaceAll(string(b), CRLF, NL)
	return Key{Name: KPaste, Text: strings.ReplaceAll(s, CR, NL)}
}
