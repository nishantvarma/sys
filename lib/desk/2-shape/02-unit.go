// unit is a part that nothing joins: a shape in brackets, or a word, and what
// it takes, and a + for as many as fit. One blank in a word parts nothing.
var unit = regexp.MustCompile(
	`^(?:\((.*)\)|(_|[^\s|/():>*]+(?: [^\s|/():>*]+)*))` +
		`(([:>*])([1-9]\d{0,3}))?(\+?)$`)
