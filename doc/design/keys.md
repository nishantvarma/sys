# keys: a plain editor's, said by name, and one set for reading

**There are two sets of keys.** One edits text, and means what it means in any plain editor. The other reads, and is the same in every view.

## The keys that edit

```
arrows        a letter, a line; with ctrl a word
home end      the line's start, its end; with ctrl the text's
pgup pgdn     a page
shift         on any of these: the selection grows or shrinks to where the
              caret goes
backspace     the letter before the caret, and delete the one after, or what
delete        is selected; with ctrl a word
ctrl-a        all
ctrl-x c v    cut, copy, paste, through X's clipboard
ctrl-z y      undo, redo
ctrl-s        save
```

A word is a run of letters, digits and _, or of other marks (`lib/tty/6-line/05-class.go:/func Class/`). The caret sits between letters, so one shift and arrow holds one letter.

The case, carried through: the caret at the start of Its lines ran short.

```
shift-right         I is held
ctrl-shift-right    Its and the space after it
shift-end           the line, but not its break
X                   X is the line
home, delete        the line is empty
```

ed's insert is a plain editor by these keys, and its normal mode reads them too, but for backspace and ctrl-delete. There the caret sits on a letter, so shift-right holds that one and the next (`cmd/ed/README.md:/In insert the ends/`). A prompt's line takes those that move, delete and paste along one line, on the terminal and in sys's window, through one function (`lib/tty/6-line/02-edit.go:/func Edit/`).

## The name is the message

A view names a key and what is held with it, C- for ctrl and S- for shift, as in C-S-RIGHT (`lib/tty/1-key/05-held.go:/func Held/`). A program binds the name and never the bytes, so a key reaches it alike from a terminal, a window or a test (`doc/design/view.md:/a verb by name/`). tty reads the names from what a terminal sends, and x11 from what X says of a key (`lib/x11/3-heard/04-names.go`).

Another program's window in a tab has its keys from X, and sys takes one of them, the prefix. So a key that needs no prefix elsewhere, f1, goes after it there, and the program loses none (`cmd/wm/7-window/12-input/10-bound.go`).

## One set for reading

It is one table, which every view reads and its ? lists first (`lib/view/6-keys/05-reads.go:/var reads/`):

```
g G           the first row, and the last
j k           down and up a row
pgup pgdn     a page
/ n N         search, then the next match and the one before, round
right         show a part more, then go in; at the end, open the row; l is right
left          shut the part you are on, or go to the one it is in
L H           show every part whole, and fold every part
{ }           the part before that folds, and the next
```

The last four are an outline's: read's, the diff's and hist's. fm and info show a list; in fm right goes in and left goes out, and in info right runs the row's verb. h is no arrow, for it is hist.

Then each view adds its own, in a table of its own (`doc/design/direction.md:/adds only its few acts/`). ] and [ walk these in every one, and in ed (`sh/c:/go to the next of these/`), and - goes back to where you were. Four more keys are in every one and mean the same in each: enter opens what the row names, or runs it where it is a verb, ? lists the keys, q is done here, and Tab goes back. On a desk q goes back to fm, and in fm it ends the desk, once you answer y. Esc goes back to fm too, but not from ed: there it stops typing and drops the selection, so esc esc, a habit of vim's hands, does not leave.

## One letter a verb

**A key is a way to say a verb** (`doc/design/view.md:/## A verb by name/`), so its letter is the shell's word (`doc/design/language.md:/## Verbs/`), in fm and in every lens. One chart has them all, `doc/usage.md:/## The verbs/`. ed types, so it keeps its own.

- A key that goes to a lens takes your eye there, and the word leaves it at the prompt, for a key is pressed to look and a word is a step in what you type.
- d shows and never removes. X removes, in fm and in the diff, where it discards, and it asks first, for a key is easily hit.
- ! runs the row, where it is a program. It is a sign and no letter, for at a prompt there is no such verb: the name alone runs it.
- rename has no key: a cut put where it stands finds its own name taken. While a name is taken p asks for another, and offers that one to edit (`cmd/fm/4-actions/05-clip/06-free.go`), so, like the words x and t, the key writes over nothing.
- c is for a row that moving did not make this: in hist, and in read on a folder, whose files fm picks.
- s stages in the diff, which has no search but /. It is the one letter with two verbs.
