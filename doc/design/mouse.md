# mouse: acme's three buttons, said in sys's verbs

**A button means one thing in every tab**: the shell's, ed's and fm's. Each says a verb of the word under the pointer. The eye is where your keys go.

```
left     select   the word becomes this, and every tool that follows it
                  goes there; the eye stays where you pressed
right    open     what it names opens, by its kind, and the eye goes there
middle   put      it goes to the terminal: a shell waits for your Return, and a
                  program that t % started runs it
```

In fm and in a view the thing under the pointer is a row, and left stands on that, and it is this.

In tmux one script stands behind all three, `sh/click`: click -c, click and click -a. sys's window runs c itself for the left one. In the language they are c, o and p (`doc/design/words.md:/## Sentences/`). On a tag, an edge and the ground they are the desk's (`cmd/wm/README.md:/## The hand writes the text/`).

The case, carried through: a terminal prints sh/o:24, as grep -n prints a hit.

```
left      cur is sh/o at line 24: ed shows the line, the lens the item it is
          in, and fm stands on o in sh
right     the same, and the eye goes to ed, on line 24
middle    the whole path lands at the shell's prompt, after what is typed
          there, git log -p say; Return runs it
```

Where another program fills a tab the buttons are that program's, and say none of this. A press there gives the tab the eye first, so one click is enough to type to it (`cmd/wm/README.md:/## The eye/`).

## On a desk, what opens lands in the tab that is there for it

Opening a thing there is saying it and moving the eye. Nothing opens beside, and the desk keeps its shape. e asks fr for the name edit, o for fm and click -a for the terminal, and fr answers in tmux and in sys's window alike (`cmd/fr/2-verbs/04-do/14-hand/01-hand.go`). A plain tmux window has no names, so there a verb opens a pane, in the stack beside the shell (`tmux/conf:/main-vertical/`).

Opening leaves cur on what a desk can show, a text or a folder. A PDF opens in a viewer of its own and cur stays, so a reading list keeps its place while its books open (`sh/o:/leaves the desk as it was/`). A left click says whatever has an address, a url or a commit too, so that the next verb means it.

## Which word a click takes

- One word is resolved to what it names, its punctuation dropped, in the folder the shell that printed it is in.
- A click inside a selection takes the selection, as in acme. Several words are a phrase, which the middle button puts as it came, for it is a command and no name.
- In a text, what stands between backticks is one word when it names a file, so `sh/o:/fn say/` opens from either of its words, and a link is its target. A name is looked up in the file's folder, and a path in each folder above too (`lib/tree/5-click/09-found.go`).
- In ed, left is the line and not the word. ed follows cur, so a click on a path in a text would trade the text for the file it names (`cmd/ed/6-commands/06-file/04-say.go`). A right click, there and in a view, is a left one first, so that this is the line of a link before the link is followed, and - comes back to it. Only a click in a selection leaves the cursor, for it takes what is selected (`lib/tree/5-click/02-inside.go`).
- tmux would split a word at / and :, and give o for sh/o:24. One line makes the address a word (`tmux/conf:/set -g word-separators/`).

A right click on a word that names a program opens its text, as o and fm's enter do, for a slip on ./install in a note must run nothing. To run one is the key !, which no click says, or the middle button's: its name is put at the prompt, and Return, which you press, runs it. One that is no text o refuses, as it does all that nothing opens.

## The top line goes up, and back

The head of fm and of each view is the way down to where you are, and a folder in it is a name like any other: on sh, in the head of sh/o, left makes sh this, so the view shows it and fm stands on its row, and right opens it, in fm. At its right end it says where you were, - o:24, which is the key and the place it leads to, and a click there is the key, as a click on a word in acme's tag is the command. So a hand on the mouse needs no key to come back, and a hand on the keys sees what - would do: the line shows both places, this and -, and the key trades them. A place that is gone is not shown, for the key would lead nowhere. The program says the word beside its tree (`lib/tree/3-note/08-was.go`), and the one view that tmux and the window share draws it and hears the click (`lib/view/5-screen/08-head/06-aside.go`).

## This is underlined

In a terminal of sys's window the word a left click selected has a blue line under it while it is this, until the next key or press (`cmd/wm/6-mouse/10-select/03-lit.go`). c says whether it is, and the window knows none of c's rules, so what c can read is marked, HEAD and a link too. Only that spot is marked, wherever output moves it, so the same text typed again stays plain. It is no selection. ed, fm and the lens need no line, for there the cursor goes to what was clicked. tmux can mark no cell of another program's, so its message line says what cur became (`sh/click:/a left click stops here/`).

## The edge goes back

A terminal keeps thousands of rows, and a notch of the wheel is three. So its last column is a bar while the pointer is on it: a mark, as long as the screen is to all the rows, that goes where a press or a drag takes it (`cmd/wm/7-window/13-mouse/05-slide.go`). It is drawn over the text and only then, so no column is lost to it, and it hides half a second after the pointer's last move, in tmux and in the window alike (`tmux/conf:/pane-scrollbars/`, `cmd/wm/7-window/11-term/02-wide.go`). Where there is nothing to go back to, at a new prompt or in less, the column is as any other.

What is selected is text, and not a place on the screen. So a drag held past the top or the foot goes on while the hand is still, and takes more than a screen (`cmd/wm/7-window/13-mouse/09-pull.go`), and a mark goes up with its text while a program prints (`cmd/wm/5-host/07-handle/03-printed.go`).

## Two clicks, and three

One click points. The next ones on the same spot select text, to copy or to change:

```
one      the word becomes this, or in ed the line, as above
two      the word is selected; in ed, on a bracket or a quote, what its pair
         holds
three    the line is selected
```

**What is under the pointer decides**, so there is no order to learn: a letter gives its word, either bracket or quote of a pair gives all between the two, and a third click gives the line, whatever the second gave.

- The pair stays out, so what is typed or put next goes between the two. Where a { ends its line and its } starts one, it is the lines between, whole, so y, p and > take them as lines (`cmd/ed/2-motion/19-within.go`).
- A quote and a < pair on their own line alone, for an apostrophe and a less than have no other half. A mark that nothing pairs with is a word of marks (`cmd/ed/2-motion/17-match.go`). m selects a pair by the same rule, its two ends with it.
- A word in ed is what w takes, less the space after it. In a terminal it is what stands between blanks, so an address is one. A line there is one as it was written, over all the rows it wraps on, and the copy joins them (`cmd/wm/4-term/05-click/06-marks.go`).

A view counts the presses, and says the second as the key DOUBLE and the third as TRIPLE, on the letter pressed (`lib/tty/1-key/08-press.go`). What they select is the program's to say, for the selection is its own, so in ed they are two rows of its key table (`cmd/ed/3-mode/09-plainkeys.go`). A terminal has no such program to ask, and its host selects: sys's window (`cmd/wm/4-term/05-click/04-marked.go`), and tmux by its own bindings, which on a blank take the word before it, where ed and the window take none. Both know words and lines, and pairs are ed's.

A row of fm or of a view has no text to select, so there two clicks are a right one, and open it (`lib/view/6-keys/20-mouse.go`).

## The text goes in as a paste

click -a pastes and does not type. bash takes a paste as text and never as its keys, so nothing in it runs. It goes only to a shell at its prompt, or to the pane you marked, for a program would read the text as its keys (`cmd/fr/2-verbs/04-do/15-program/05-busy.go`).

A program that t % started, python3 say, is there to be talked to, so it runs what it is sent, and the eye stays where you are. ed's enter goes the same way, so the hand and the key are one (`cmd/ed/6-commands/07-desk/01-send.go`), and both are p %1, said by fr hand in one step, for four scripts would take three times as long. `cmd/fr/test/talk_test.go` holds them to it. A word that names nothing goes as it came, for sum(a) is no file. Python ends a block at an empty line, so what it is sent is laid out as a person would type it (`lib/prompt/1-prompt/02-typed.go`), which loses a blank line before an indented one, in a long string too. Any other program gets the text as it is.

## Selected, and copied

X has a place for what was selected, and one for what was copied:

```
primary      what was selected last: the mouse fills it, in ed and in a
             terminal, and shift and a middle click pastes it
clipboard    what was copied: a copy key fills it, and so does the mouse in a
             terminal, and a paste key pastes it
```

In a terminal selecting is copying, for its text cannot be typed over, so what is selected there is meant for another place. In ed it is not: there you copy one, select another and paste over it, and a selection that filled the clipboard would lose what was copied. Blanks alone are nothing to copy, and the clipboard stays as it was (`tmux/conf:/set -s copy-command/`, `cmd/wm/7-window/13-mouse/06-oncells.go`).

X is the view's, so a program that copies says what, and to which of the two, and runs nothing itself (`doc/design/view.md:/## Messages, not calls/`, `cmd/ed/6-commands/04-edit/08-yank/07-primary.go`).

A drag in a terminal leaves cur alone, or a path dragged to paste into ed would first take ed to its file (`tmux/conf:/MouseUp1Pane/`, `cmd/wm/7-window/13-mouse/03-onterm.go`). Two clicks begin with one, which makes the word this, so such a path is better dragged. In ed the press that starts a drag is a click, so its line becomes this.

In fm a drag chooses the rows it covers, and lets go of any other, as one in ed selects (`cmd/fm/4-actions/04-choose/02-drag.go`). It begins on the row beside the one pressed, for a hand that clicks is not still (`lib/view/6-keys/20-mouse.go:/a hand that is not still/`).

A paste lands where typing goes, in the tab with the eye and not the one under the pointer. It is text to every program: ed puts it in, and fm and the lens, which type nothing, drop it (`lib/tty/2-code/03-modes.go:/Paste has a paste/`).

## Who carries the word, and who opens it

- tmux carries the word. It always runs, it names every pane, and it hands the word over in a pane option and never in a command line (`tmux/conf:/set-option -pF @p/`), so no text on the screen can run.
- The rules ask the system, is this a file, is this a commit. They are two scripts, `sh/c`, what a word names and the verbs of its kind, and `sh/o`, what opens a file, and fm's o, the verb and the right click share them.
