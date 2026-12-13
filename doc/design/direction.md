# direction: small programs round one shared thing

**sys is small programs round one thing, this, which a file called cur holds** (`doc/design/language.md`). Each layer speaks one small language, whole. An idea that fits no layer's language falls out, for a fragment is how a design breaks.

```mermaid
flowchart LR
  word[a word] -->|c| cur
  click[a click] --> cur
  key[a key] --> cur
  cur --> fm
  cur --> ed
  cur --> ol
```

Each of the three goes there and draws it, and you point again. A word goes through c, which finds what it names, and so does a click in a terminal. fm, ed and ol know their rows, and write cur themselves.

A change has to pass two questions. Is it the smallest thing that does the job? Does it help a person see or point? If not, it is the shell's work, or git's.

## The references

Two systems are what a choice is checked against, and neither is copied.

```
Plan 9    acme's mouse, sam's addresses, the plumber, rc; everything is text
          or a file
Oberon    any text is a command; the screen is tiled into viewers; one person
          can understand the whole system
```

sys borrows tmux and can do without it: it has a window of its own, with vt the terminal in it.

## The layers, and the note of each

```
word      verb [noun] [words]                        doc/design/language.md
click     three buttons, each a verb                 doc/design/mouse.md
key       ed's type, and a view's read, one set      doc/design/keys.md
tool      ed types                                   doc/design/ed.md
          all others read: fm, and ol's lenses       doc/design/lens.md
frame     slot [share] [command], its tabs under it  doc/design/fr.md
host      one contract, two hosts: tmux, the window  doc/design/fr.md
message   draw ask copy, then key answer size        doc/design/view.md
desktop   draw copy paste, then key mouse size       doc/design/view.md
node      a kind, never a look                       doc/design/view.md
state     a file each, for any tool to read          doc/design/state.md
program   a tree of files, a declaration each        doc/arch.md
```

Two notes are of no one layer: `doc/design/speed.md`, where the time goes, and `doc/design/todo.md`, how the plan is kept.

## The target: two faces

Text with addresses is the one shape of data. A reader turns a thing into indented lines, each with its address, or its row's name where it has none, first when printed, as grep prints a hit (`cmd/ol/8-run/03-print.go`). So a new kind of thing is a new reader and a small table of keys, never a new program.

```mermaid
flowchart LR
  thing[a thing] --> reader[its reader] --> lines[indented lines]
  lines --> ed[ed types]
  lines --> view[a view reads]
```

There are two faces and not one, because typing is hard and reading is simple: folds and acts inside ed would bury the simple in the hard. ed keeps its own keys and grows no modes. Every view reads with one set of keys, and adds only its few acts:

```
render     none
diff       A C E P R s u X
history    A C P R
inspect    enter, which runs the verb of its row, and p x X, which run theirs
fm         its file acts
```

fm is a view on a folder.
