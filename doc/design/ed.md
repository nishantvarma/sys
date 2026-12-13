# ed: one selection, two ends

**What ed's verbs act on is one selection.** Its shape is read off its two ends, the anchor, which stays, and the head, which moves, so there is no mode to leave (`cmd/ed/5-editor/03-read/03-whole.go:/a.col == 0/`):

```
caret    the ends meet
lines    it starts at a line's start and ends on a line's break
span     anything else
```

A word of one letter and a blank line are selected like any other, though their ends meet as a caret's do. So one fact is kept beside the ends, that a key took the letter there, and the next move lets it go (`cmd/ed/1-buffer/02-sel/04-sel.go:/took/`). The cursor hides that letter, so the two look alike, and the first w on a bracket shows nothing.

You select first, then act, so a change is a noun and then a verb. Every key takes one shape to the next:

```
point   h l 0 $ g G :       a caret, there
carry   j k pgup pgdn       the same, but whole lines move as they are
aim     w b e m { } f t     a span, from here to there
find    / n N *             the match
shape   x %                 the line, or all; x again adds a line
extend  v                   point, carry, aim and find move the head alone,
                            whole lines a line at a time; : and an edit
                            let go
grow    shift and a motion  as extend, for that key alone
clear   space esc           a caret
verb    the act keys        by what became of the text, below
```

## What a verb leaves

```
removed    d D X J        a caret where it was
inserted   i a A o O c C  a caret on its last letter, so p p p pastes three
           p P            and typing goes on
kept       r ~ > < = |    the selection, on the same text; = its lines
copied     y              a caret at its head; the register holds it
```

. says the last change again. With something selected it says the verb, on that. With nothing selected it says the noun first, so w d . takes the next word, and after /old and c new each . renames the next match (`cmd/ed/7-loop/12-keep/02-learn.go`). Only d takes any noun so. c leaves the cursor on what it typed, and w from there would take that again, so c takes a search alone. A noun that finds nothing changes nothing.

**Q to Q is a change of your own making**: what is typed between them is one, and . says all of it, /, : and | with what they were given. 5. says it five times, and a key that finds nothing, a search or a move with nowhere to go, ends it there. It has no name and no register, for it is the last change, as a word deleted is (`cmd/ed/6-commands/04-edit/11-repeat/03-record.go`). The keys do their work as they are recorded, and u takes them back one at a time.

```
Q /be c X esc Q    be becomes X, and the change is kept
.                  the next be
9.                 the rest, till none is found
```

A verb that keeps the selection takes another: xx > > indents twice. This is cur's rule one level down (`doc/design/language.md:/cur follows what the verb made/`).

c leaves the space at the ends of what it changes, so w c new keeps the space before the next word, x c the line's indent, and } c the blank line past the paragraph (`cmd/ed/5-editor/03-read/04-inner.go`). w takes that space for d's sake, and e does not. vim makes cw an exception for this; here it is what c does to anything selected. * looks for the text without it, so w * finds the word at a line's end too, and a word only whole: * on s passes rows by, where / s stops in it (`cmd/ed/2-motion/13-isword.go`).

y lets the selection go, so x y j p copies a line below the next one. p over a selection replaces it and leaves the register as it was. The space at its ends stays, as with c, but where the register brings its own (`cmd/ed/5-editor/03-read/05-room.go`). In the place of whole lines, c and p leave whole lines, so the line below never joins on.

J puts one space in the place of a line's break and the blanks around it, and none where either line is blank. The caret is on that space, so J d joins with none.

> and < move a line by the file's own step, a tab or the fewest spaces a line of it starts with, so no file mixes the two (`cmd/ed/1-buffer/04-read/08-indent.go`). Tab in insert is still a tab.

## Lines are carried

On whole lines j and k move the lines and do not drop them: lines 1 to 4 become 2 to 5. A move keeps its own distance, a line for j and a page for pgdn, and at either end of the text the block stops with its height kept (`cmd/ed/6-commands/01-move/15-movehead.go:/whole/`). With v or shift on, j and k add lines instead, or drop them, and the lines stay whole (`cmd/ed/6-commands/01-move/17-toline.go`).

A blank line is a line too: x takes it alone, and lines are carried across it, where a caret walks through. w, e and b take no line's break, so a line of one word is a word to them, and a line to x. From a line's start } takes whole lines, down to the next blank one, and { takes those above it, up to the blank one before. Either again takes the next paragraph and none of the last, as w w takes the second word (`cmd/ed/6-commands/02-select/15-aimpara.go`).

## Insert

In insert the ends sit between letters, as a plain editor's caret does (`doc/design/keys.md`), so shift-right holds one letter where normal's holds two. esc steps back onto the last one (`cmd/ed/5-editor/03-read/06-kept.go`), and undo, u in normal and ctrl-z in both, gives back what an edit took. As in a plain editor, what is typed past an arrow or a click is undone by itself.

## Every command is a verb

**| gives the selection to a command of the shell, and what it prints takes its place** (`cmd/ed/6-commands/04-edit/07-pipe/01-pipe.go`). So ed has no key to sort, to count or to number, and none for an AI, which is one more command.

```
x x |   sort                          the two lines, sorted
} |     claude -p 'improve this'      the paragraph, written better
u                                     the old one back
```

It works on the text ed holds, unsaved lines too. The new text is left selected, so another | goes on from there. Lines stay lines, and a part of one gains no break. The space around it stays, as with c, so the paragraph keeps the blank line past it. A command that fails changes nothing, and ed says the first line of its error. ed waits till the command ends.

**The same from a prompt goes through ed too.** While ed holds a change unsaved, the text is a file that ed shares (`cmd/ed/7-loop/14-share.go`): r a.md reads it, and p a.md:3,4 puts into it (`sh/p`). ed hears that and takes it as one change of its own, which u undoes, so there is one copy of the text and the disk waits for s (`cmd/ed/7-loop/15-hear.go`).

## The file

ed keeps one fact about its file, the sum of the text it last read or wrote (`cmd/ed/1-buffer/03-file/04-save.go:/sha256/`). s writes over that text and no other. If another program wrote the file since, R reads it, and u then brings your text back over it, so what you write over has been on your screen. It is the sum and not the time, so a rewrite with the same text is no change, and an undo back to that text leaves nothing unsaved.

s also leaves a file that ed may not write, which says read-only in the foot, or cannot read to compare. A byte that is no UTF-8 is kept as it is and written back (`cmd/ed/1-buffer/03-file/03-runes.go`).

## The selection is this

**ed is open while it runs.** The lines selected are cur, so any verb at any prompt acts on them, and ed needs no command line of its own (`cmd/ed/6-commands/06-file/05-mean.go`). Half a line selected is its line, for nothing smaller has an address; enter sends the half. A move with nothing selected says nothing, or the lens would turn at each j. Only an ed that follows cur does this, as in a frame.
