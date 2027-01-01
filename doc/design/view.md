# view: a program and its view, and the messages between them

**A program says what to show, as nodes. A view draws them and hands back what the person did.** fm does what a file manager does and ed what an editor does; how either looks is the view's, a terminal's (`lib/view/1-term`) or sys's window (`cmd/wm/README.md`). They are nodes and not cells, so that each view can draw a thing its best way.

## Messages, not calls

```
to the view      draw     the tree and the status line; of the tree it drew
                          last, the cursor alone
                          (`lib/tree/1-node/04-cursor.go`), and of a text
                          drawn again, the lines that changed
                          (`lib/tree/1-node/06-stand.go`)
                 ask      a question, for the bottom line, which a line typed
                          answers, or, where it asks y or n, the next key
                 copy     text, for X's clipboard, or its primary selection
to the program   key      its name, the row it was said on, the letter a click
                          fell on, and the text of a paste
                 answer   the line typed
                 size     how much the view shows
```

In one process a message is a call with plain data, and down a pipe or a socket it is a line of JSON (`lib/tree/2-wire/01-msg.go`). So a program draws without knowing its view; it asks only whether it has a terminal, to run a command on and to page its help. A message joins only when a view needs one: down a pipe help is nodes, drawn as any others are (`lib/tree/6-help/01-help.go:/func Help/`).

## Who holds what

```
program    the data, the cursor and the selection: what its verbs act on
view       how it shows: what is folded, and how each kind looks. It moves the
           cursor among what it shows, and tells the program where it landed
between    a key, or a verb by name, copy, and the program's table knows both
```

## A verb by name

A key is one way to say a verb, and a message is another, with no key in it, so that a script does not break when a key moves:

```mermaid
flowchart LR
  key[a key, y] -->|its table| copy[copy]
  script[a script] -->|by name| copy
  copy --> fm[fm copies b.txt]
```

```
{"key":{"verb":"copy","node":"/w/b.txt"}}
{"key":{"verb":"pipe","node":"/w/a.md:3,5","text":"sort"}}
```

- fm, a lens and ed each take their own verbs, each in one table (`cmd/fm/4-actions/01-table/02-bindings.go`, `cmd/ol/7-keys/02-lenskeys.go`, `cmd/ed/3-mode/12-sayings.go`), and i %fm prints it (`sh/i`). A verb it has not it says, and changes nothing.
- The node is the row, or in ed the lines, a.md:3,5, whole, and for a.md all of them. In fm that row alone is meant, whatever is chosen. With no node it is the cursor's, or what is selected.
- p says one from a shell, p %fm out, in sys's window alone: in tmux a tool hears its terminal, and so only keys.
- The text is what the verb would ask for: put's new name, pipe's command. Without it the verb asks. fm's remove asks whoever says it, and ed's no one, for undo brings the lines back.
- ed's keys stay a way to type, 3w and x d, for they are its language: a person builds with them, and a program says the verb. So . never says a program's verb again.

## Kinds, never looks

A node says what it is, its kind, and never how it looks, as everywhere in sys (`doc/design/direction.md:/A thing says what it is/`). That is troff's way: one stream, and each device draws it its best. The kinds are few, and one table has their looks (`lib/look/3-kinds/02-looks.go:/var looks/`). A kind that a view does not know it draws as text, so a new kind breaks no view.

```
a note       title section para row item step code table
a table      line, one of its lines; cell, what stands between two |s
a program    type func value
a run of     addr, an address or a link; name, what a declaration names;
letters      strong, what is stressed; mark, an item's number
a folder     folder file link exec bad
a diff       section file hunk, then add del same meta, its lines
a history    commit
any text     line, by its indent
a lens       waits, why it shows nothing
a tree       outline, rows that fold; text, ed's lines; help, a program's
             keys, each a key
```

What is heavy goes by its name, an image by its path, and a chart is a code like any other (`cmd/ol/README.md:/## A chart in a note/`).

The structure is the tree and not a language of ours. Folders carry it down to a file, and in a file the writer's own marks carry the rest: a heading, an indent, a bullet, a fence. Nor is there a plugin system: a kind is one that the views know, and what is hard to draw is a package that gives text back, as `lib/pic` does.

## How much of a part shows

An outline is rows that fold. A part holds other rows, as a section or a function does; a leaf holds none, as a table does.

```
part   folded     its row alone
       unfolded   the rows of its parts
       whole      its text too
leaf   row        its first line, and at the right what that hides
       whole      its text
```

→ shows one step more, and ← a part one step less; where there is no step more → opens the row, and where there is none less ← goes to the part it is in, which stays as it is. L shows every part whole, and H folds every one. All of it starts whole, whatever its kind, so no key has to know a kind (`lib/view/2-tree/03-shown/02-iswhole.go:/func (v *Term) isWhole/`). A fold is kept by its row's address, so it is there when the tree is read again, until a line put in above it moves the address.

## The console: where a program's own programs run

What a program runs, fzy for a pick or a script that pauses, needs a terminal. On a terminal the program steps aside for it. Down a pipe it has a console, a terminal that its host starts it on (`cmd/wm/4-term/01-open/02-open.go:/open starts c on a pty/`). When a key makes something write there, sys's window shows the console in the program's place, and the keys go to it, until the program draws again.

## The desktop, the same way

Between the window and the desktop go messages too, a step further out, and lib/win is the list of them (`lib/win/1-win/01-window.go`):

```
to the desktop   draw     the window, a picture, and where the slots are in it
                 shape    how the pointer looks: a hand on a name, say
                 point    where the pointer goes, as the eye moves
                 copy     text, for the clipboard or the primary selection
                 paste    a wish for that text, which comes as a key
                 full     full screen, on or off
                 alert    a wish for a look, as a bell is
                 slot     a place for another program's window, of a size
                 close    a wish for the window in one to close
to the window    key      its name or what it types, and what is held with it
                 mouse    where it is, and which buttons are down
                 size     how big the window is, first and when that changes
                 filled   whether another program shows a window in a slot,
                          and what that says of itself, if it came alone
```

- No message waits for an answer. A paste comes when the program that has the text gives it, and a slow one holds nothing up.
- No message knows a group, a tab, a letter or a colour. A new thing to see is a kind, and each view draws it.
- A slot lies over the picture, for X has every window over what is drawn. So the picture goes with where each slot is and what lies over that, and X shows what is left of it (`lib/x11/2-asked/12-show.go`).
- X is known in one place, `lib/x11`, which opens lib/win's window by Xlib. So the window's tests run it on a window in memory (`cmd/wm/test/rig_test.go:/memory is/`), and x11's run on an X server that has no screen (`lib/x11/test/x11_test.go`).

## The status line, at the bottom, in every view

At the left stands the program's word, what just happened or what it asks. At the right stands its state, a lens's name or edit, [2] chosen or cut:3, and where the cursor is. ed says its mode first, then its file, with + while the text is unsaved, and held while that keeps it from cur's file.
