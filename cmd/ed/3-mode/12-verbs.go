// verbs are what ed can be asked, by name.
func verbs() []saying {
	return []saying{
		{"copy", "y", (*editor).yank},
		{"help", "?", (*editor).help},
		{"next", "]", (*editor).walkOn},
		{"pipe", "|", (*editor).pipe},
		{"previous", "[", (*editor).walkBack},
		{"put", "p", (*editor).put},
		{"quit", "q", (*editor).quit},
		{"redo", "U", (*editor).redo},
		{"reload", "R", (*editor).reload},
		{"remove", "d", (*editor).del},
		{"return", "-", (*editor).walkWas},
		{"save", "s", (*editor).doSave},
		{"search", "/", (*editor).search},
		{"undo", "u", (*editor).undo},
	}
}
