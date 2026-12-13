# mouse: acme's three buttons, said in sys's verbs

**A button means one thing in every pane**: the shell's, ed's and fm's. Each says a verb of the word under the pointer. The eye is the pane keys go to.

```
left     select   the word becomes this, and every tool that follows it
                  goes there; the eye stays in the pane pressed
right    open     what it names opens, by its kind, and the eye goes there
middle   put      it goes to the terminal: a shell waits for your Return, and a
                  program that t % started runs it
```

In tmux one script stands behind all three, `sh/click`: click -c, click and click -a. gio's window runs c itself for the left one. In the language they are c, o and p (`doc/design/language.md:/## Sentences/`).

The case, carried through: the shell in a frame prints sh/o:24, as grep -n prints a hit.

```
left      cur is sh/o at line 24: ed shows the line, the lens the item it is
          in, and fm stands on o in sh
right     the same, and the eye goes to ed, on line 24
middle    the whole path lands at the shell's prompt, after what is typed
          there, git log -p say; Return runs it
```

## In a frame, the frame is where it lands

Opening a thing there is saying it and moving the eye. Nothing opens beside, and the frame keeps its shape. e asks fr for the edit tab, o for fm and click -a for the shell, and fr answers in tmux and in gio's window alike (`cmd/fr/3-verbs/10-hand/01-handverb.go`). A plain tmux window names no pane, so there a verb opens one below, in the stack beside the shell (`tmux/conf:/main-vertical/`).

Opening leaves cur on what a frame can show, a text or a folder. A PDF opens in a viewer of its own and cur stays, so a reading list keeps its place while its books open (`sh/c:/and leave cur/`). A left click says whatever has an address, a url or a commit too, so that the next verb means it.

## Which word a click takes

- One word is resolved to what it names, its punctuation dropped, in the folder the shell that printed it is in.
- A click inside a selection takes the selection, as in acme. Several words are a phrase, which the middle button puts as it came, for it is a command and no name.
- In a text, what stands between backticks is one word when it names a file, so `sh/o:/test -x/` opens from either of its words, and a link is its target. A name is looked up in the file's folder, and a path in each folder above too (`lib/outline/8-click/05-found.go`).
- In ed, left is the line and not the word. ed follows cur, so a click on a path in a text would trade the text for the file it names (`cmd/ed/6-commands/06-file/04-say.go`). A right click, there and in a view, is a left one first, so that this is the line of a link before the link is followed, and - comes back to it. Only a click in a selection leaves the cursor, for it takes what is selected (`lib/outline/8-click/09-inside.go`).
- tmux would split a word at / and :, and give o for sh/o:24. One line makes the address a word (`tmux/conf:/set -g word-separators/`).

A right click on a word that names a program runs it, as o and fm's enter do, for a button that read a script here and ran it there would mean two things. It asks nothing, for the terminal below shows what ran and holds what it printed. A line of a program, build:1, is a place in its text, and opens in ed.

## The top line goes up, and back

The head of fm and of each view is the way down to where you are, and a click on a folder in it goes up there. At its right end it says where you were, - o:24, which is the key and the place it leads to, and a click there is the key, as a click on a word in acme's tag is the command. So a hand on the mouse needs no key to come back, and a hand on the keys sees what - would do: the line shows both places, this and -, and the key trades them. A place that is gone is not shown, for the key would lead nowhere. The program says the word beside its tree (`lib/outline/3-note/09-was.go`), and the one view that tmux and the window share draws it and hears the click (`lib/view/5-screen/10-head/06-aside.go`).

## This is underlined

In a terminal of gio's window the word a left click took has a blue line under it while it is this, until the next key or press (`cmd/gio/6-mouse/09-take/03-lit.go`). c says whether it is, and the window knows none of c's rules, so what c can read is marked, HEAD and a link too. Only that spot is marked, wherever output moves it, so the same text typed again stays plain. It is no selection. ed, fm and the lens need no line, for there the cursor goes to what was clicked. tmux can mark no cell of another program's, so its message line says what cur became (`sh/click:/a left click stops here/`).

A double click is a right one in every pane, for a touchpad has no second button. A triple click has no meaning of its own, and tmux's, which copied the line to the clipboard, is taken away (`tmux/conf:/a triple click/`).

## The text goes in as a paste

click -a pastes and does not type. bash takes a paste as text and never as its keys, so nothing in it runs. It goes only to a shell at its prompt, or to the pane you marked, for a program would read the text as its keys (`cmd/fr/3-verbs/10-hand/02-handed.go`).

A program that t % started, python3 say, is there to be talked to, so it runs what it is sent, and the eye stays where you are. ed's enter goes the same way, so the hand and the key are one (`cmd/ed/6-commands/07-frame/03-send.go`), and both are p %panel, said by fr hand in one step, for four scripts would take three times as long. `cmd/fr/test/talk_test.go` holds them to it. A word that names nothing goes as it came, for sum(a) is no file. Python ends a block at an empty line, so what it is sent is laid out as a person would type it (`lib/prompt/1-prompt/02-typed.go`), which loses a blank line before an indented one, in a long string too. Any other program gets the text as it is.

## Selected, and copied

Pointing says which thing is meant, and changes nothing until a verb is given. So selecting is not copying, and X has a place for each:

```
primary      what was selected last: a drag in ed or in a terminal fills it,
             and shift and a middle click pastes it
clipboard    what was copied: a copy key fills it, and a paste key pastes it
```

A drag that filled the clipboard would lose what was copied, and copy one, select another, paste over it could not be done. A drag in a terminal leaves cur alone too, or a path dragged to paste into ed would first take ed to its file (`tmux/conf:/MouseUp1Pane/`, `cmd/gio/8-window/13-mouse/06-mouse.go`). In ed the press that starts a drag is a click, so its line becomes this.

In fm a drag chooses the rows it covers, and lets go of any other, as one in ed selects (`cmd/fm/4-actions/33-drag.go`). It begins on the row beside the one pressed, for a hand that clicks is not still (`lib/view/7-keys/19-mouse.go:/a hand that is not still/`).

A paste lands where typing goes, in the pane with the eye and not the one under the pointer. It is text to every program: ed puts it in, and fm and the lens, which type nothing, drop it (`lib/tty/4-term/14-paste.go`).

## Who carries the word, and who opens it

- tmux carries the word. It always runs, it names every pane, and it hands the word over in a pane option and never in a command line (`tmux/conf:/set-option -pF @p/`), so no text on the screen can run.
- The rules ask the system, is this a file, is this a commit. They are two scripts, `sh/c`, what a word names and the verbs of its kind, and `sh/o`, what opens a file, and fm's o, the verb and the right click share them.
