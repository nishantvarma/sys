# view: a program and its view, and the messages between them

**A program says what to show, as nodes. A view draws them and hands back what the person did.** fm does what a file manager does and ed what an editor does; how either looks is the view's, a terminal's (`lib/view/1-term`) or gio's window (`cmd/gio/README.md`). They are nodes and not cells, so that each view can draw a thing its best way.

## Messages, not calls

```
to the view      draw     the tree and the status line; of the tree it drew
                          last, the cursor alone
                          (`lib/outline/1-node/04-cursor.go`), and of a text
                          drawn again, the lines that changed
                          (`lib/outline/1-node/06-stand.go`)
                 ask      a question, for the bottom line, which a line typed
                          answers, or, where it asks y or n, the next key
                 copy     text, for the clipboard
to the program   key      its name, the row it was said on, the letter a click
                          fell on, and the text of a paste
                 answer   the line typed
                 size     how much the view shows
```

In one process a message is a call with plain data, and down a pipe or a socket it is a line of JSON (`lib/outline/2-wire/01-msg.go`). So a program draws without knowing its view; it asks only whether it has a terminal, to run a command on and to page its help. A message joins only when a view needs one: down a pipe help is nodes, drawn as any others are (`lib/outline/9-help/01-help.go:/func Help/`).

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

- fm, a lens and ed each take their own verbs, each in one table (`cmd/fm/5-run/02-bind.go`, `cmd/ol/7-keys/02-lenskeys.go`, `cmd/ed/3-mode/12-verbs.go`), and i %fm prints it (`sh/i`). A verb it has not it says, and changes nothing.
- The node is the row, or in ed the lines, a.md:3,5, whole. In fm that row alone is meant, whatever is chosen. With no node it is the cursor's, or what is selected.
- The text is what the verb would ask for: put's new name, pipe's command. Without it the verb asks. remove asks whoever says it.
- ed's keys stay a way to type, 3w and x d, for they are its language: a person builds with them, and a program says the verb. So . never says a program's verb again.

## Kinds, never looks

A node says what it is, its kind, and never how it looks. That is troff's way: one stream, and each device draws it its best. The kinds are few, and each view has one table of looks (`lib/view/1-term/10-looks.go:/var looks/`). A kind that a view does not know it draws as text, so a new kind breaks no view.

```
a note       title section para row item step code table
a table      line, one of its lines; cell, what stands between two |s
a program    type func value
a run of     addr, an address or a link; name, what a declaration names;
letters      strong, what is stressed; mark, an item's number
a folder     dir file link exec bad
a diff       section file hunk, then add del same meta, its lines
a history    commit
any text     line, by its indent
a lens       waits, why it shows nothing
a tree       outline, rows that fold
```

What is heavy goes by its name, an image by its path, and a chart is a code like any other (`doc/design/lens.md:/## A chart in a note/`).

The structure is the tree and not a language of ours. Folders carry it down to a file, and in a file the writer's own marks carry the rest: a heading, an indent, a bullet, a fence. Nor is there a plugin system: a kind is one that the views know, and what is hard to draw is a package that gives text back, as the picture does.

## How much of a part shows

An outline is rows that fold. A part holds other rows, as a section or a function does; a leaf holds none, as a table does.

```
part   folded     its row alone
       unfolded   the rows of its parts
       whole      its text too
leaf   row        its first line, and at the right what that hides
       whole      its text
```

→ shows one step more and ← one step less; L shows every part whole, and H folds every one. All of it starts whole, whatever its kind, so no key has to know a kind (`lib/view/2-tree/03-shown/02-iswhole.go:/func (v *Term) isWhole/`). A fold is kept by its row's address, so it is there when the tree is read again, until a line put in above it moves the address.

## The console: where a program's own programs run

What a program runs, fzy for a pick or a script that pauses, needs a terminal. On a terminal the program steps aside for it. Down a pipe it has a console, a terminal that its host starts it on (`cmd/gio/5-host/07-start/03-launch.go:/launch starts what runs in a pane/`). When a key makes something write there, gio's window shows the console in the program's slot, and the keys go to it, until the program draws again.

## The status line, at the bottom, in every view

At the left stands the program's word, what just happened or what it asks. At the right stands its state, a lens's name or edit, [2] chosen or cut:3, and where the cursor is. ed says its mode first, then its file, with + while the text is unsaved, and held while that keeps it from cur's file.
