// sayings are what ed can be asked, by name.
func sayings() []saying {
	return []saying{
		{"copy", "y", true, (*editor).yank},
		{"help", "?", false, (*editor).help},
		{"next", "]", false, (*editor).walkOn},
		{"pipe", "|", true, (*editor).pipe},
		{"previous", "[", false, (*editor).walkBack},
		{"put", "p", true, (*editor).put},
		{"quit", "q", false, (*editor).quit},
		{"redo", "U", false, (*editor).redo},
		{"reload", "R", false, (*editor).reload},
		{"remove", "d", true, (*editor).del},
		{"return", "-", false, (*editor).walkWas},
		{"save", "s", false, (*editor).save},
		{"search", "/", false, (*editor).search},
		{"undo", "u", false, (*editor).undo},
	}
}
