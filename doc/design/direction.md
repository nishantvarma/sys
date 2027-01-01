# direction: small programs round two shared things

**sys is small programs round two shared texts**: cur, which holds this, the thing you mean (`doc/design/language.md`), and the desk, which holds what the screen shows (`lib/desk/README.md`). Each layer speaks one small language, whole. An idea that fits no layer's language falls out, for a fragment is how a design breaks.

```
a word, by c  ─╮           ╭─▶  fm   the row
a click       ─┼─▶  cur  ──┼─▶  ed   the line
a key          ─╯           ╰─▶  ol   its parts, or its diff
```

Each of the three goes where cur says and draws it, and you point again. A word goes through c, which finds what it names, and so does a click in a terminal. fm, ed and ol know their rows, and write cur themselves.

**A thing says what it is, and something else decides how it appears.** A text says what is on the desk, and lay where it stands; a program says what a row is, and look how it is drawn. So a person, a script and an agent read the same, and only the last step is for eyes.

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
tool      ed types                                   cmd/ed/README.md
          all others read: fm, and ol's lenses       cmd/ol/README.md
desk      name  [place]  [= shape]  [what it runs]   lib/desk/README.md
host      one text, two hosts: tmux, the window      lib/desk/README.md
message   draw ask copy, then key answer size        doc/design/view.md
desktop   draw copy paste, then key mouse size       doc/design/view.md
node      a kind, never a look                       doc/design/view.md
state     a file each, for any tool to read          doc/design/state.md
program   a tree of files, a declaration each        doc/arch.md
```

Two notes are of no one layer: `doc/design/speed.md`, where the time goes, and `doc/design/todo.md`, how the plan is kept.

## The target: two faces

Text with addresses is the one shape of data. A reader turns a thing into indented lines, each with its address, or its row's name where it has none, first when printed, as grep prints a hit (`cmd/ol/8-run/03-print.go`). So a new kind of thing is a new reader and a small table of keys, never a new program.

```
a thing ─▶ its reader ─▶ indented lines ─┬─▶ ed types
                                         ╰─▶ a view reads
```

There are two faces and not one, because typing is hard and reading is simple: folds and acts inside ed would bury the simple in the hard. ed keeps its own keys and grows no modes. Every view reads with one set of keys, and adds only its few acts:

```
read       none
diff       A C E P R s u X
hist       A C P R
info       enter, which runs the verb of its row, and p x X, which run theirs
fm         its file acts
```

fm is a view on a folder.
