// setscroll makes lines top to bot the scroll region, kept on the
// screen and in order, st's tsetscroll.
func (t *Term) setscroll(top, bot int) {
	top, bot = limit(top, 0, t.rows-1), limit(bot, 0, t.rows-1)
	if top > bot {
		top, bot = bot, top
	}
	t.top, t.bot = top, bot
}
