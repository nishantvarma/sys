// folds are an outline's keys: l shows the cursor's part more, then goes in,
// and left less, then goes out, as in fm they go into a folder and out (fold);
// L and H do it to every part at once (all); and { and } go to the part that
// folds before the cursor and the next (heading).
var folds = []binding{
	{"l", "show a part more, then go in", "", fold(true)},
	{tty.KLeft, "show a part less, then go out", "", fold(false)},
	{"L", "show every part whole", "", all(true)},
	{"H", "fold every part", "", all(false)},
	{"{", "the part before that folds", "", heading(-1)},
	{"}", "the next part that folds", "", heading(1)},
}
