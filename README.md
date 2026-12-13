# sys

sys is a small place to work in a terminal. It has an editor (ed), a
file manager (fm), a viewer that shows a file in different ways (ol),
and a frame (studio) that puts them side by side with your shells, in
tmux or in a window of its own.

It is built to be read and changed, not configured. There are no
config files: keys, colours and the programs it starts are plain Go
values and short scripts. To change how something works, you edit a
few lines and rebuild.

## The big picture

Everything in sys comes from a few simple ideas:

1. **One current thing.** Every tool shares one "current thing", called
   cur: a file or a folder, maybe with a line, like
   `doc/design/mouse:3`, or a url, or a commit. Point at something anywhere and it becomes
   cur; every tool that follows cur goes there.
2. **Addresses.** A place is written as plain text, where and then what:
   `file:line`, or `repo:hash` for a commit. Any
   text on the screen that looks like an address can be clicked.
3. **Short verbs.** One-letter commands act on an address, or on cur
   when given none: `e` edits it, `o` opens it, `v` shows its git
   changes.
4. **Two faces.** You *type* in one program, ed. You *read* everything
   else in a view (fm's list, a file's outline, a git diff, a log), and
   every view reads with the same keys.
5. **Small programs, plain text between them.** Each program does one
   job, talks in plain messages, and leaves the rest to your shell and
   your own tools.

```
   you point ──► cur ──► every tool follows it
                  │
        ed        │  types text
        views     │  read it: fm, render, diff, log
        verbs     │  act on it: c e m o p r v
        studio    │  lays them out, in tmux or in sys's own window
```

Two older systems are the yardstick for every choice:

- **Plan 9**: acme's mouse, sam's addresses, the plumber that opens
  what you click, rc, and "everything is text".
- **Oberon**: any text can be a command, the screen is tiled into
  viewers, and the whole system is small enough for one person to
  understand.

They are checked against, not copied. The full design, one short rule
per layer, is `doc/design/direction`.

## Try it

```
./install   # gets what sys needs, then builds
./build     # builds into bin/, and says what sys needs that is missing
bin/studio  # inside tmux: opens the frame around this shell
```

The mouse needs sys's tmux bindings. Add this line to your tmux.conf:

```
source-file ~/src/sys/tmux/conf
```

## One example, all the way through

Say you search for something in a shell:

```
$ grep -rn 'one thing in every pane' doc/design
doc/design/mouse:3:A button means one thing in every pane: the shell's, ed's and fm's.
```

`doc/design/mouse:3` is an address: line 3 of the file
`doc/design/mouse`. Here is what you can do with it.

**Click it.** The mouse works as in acme. Each button means one thing,
in every pane:

- **Left click selects.** The word becomes cur. ed jumps to line 3, fm
  moves onto the file, and your keyboard stays where it was.
- **Right click opens.** ed opens at line 3, and your typing goes there.
  A link opens in the browser, a commit hash in `git show`, a PDF in its
  viewer.
- **Middle click hands it to your shell.** The full path is pasted at
  the prompt, and nothing runs until you press Return. Type `wc -l`,
  middle-click, Return: you have counted its lines.

Text on screen is never run by a click. If a word names a script, a
right click shows it in ed; it is something to read
(`doc/design/mouse`).

**Use a verb.** With the hit as cur:

```
e             # edit it: ed opens doc/design/mouse at line 3
o             # open it by its kind: a folder in fm, text in ed
v             # show what git has changed in this repository
git add `{c}  # c prints cur, so any tool can use it
m             # the places you touch most, a habit before a burst
c `{c -}      # go back: the place before becomes cur again
```

| verb | what it does |
|---|---|
| `c` | prints cur; given text, makes it cur |
| `e` | edits cur in ed, at its line |
| `m` | lists the places you meant, the most worth first; picking one opens it |
| `o` | opens cur by its kind; runs a script, unpacks an archive |
| `p` | opens what a word on the screen names, as a right click does |
| `r` | reads cur in the outline: the frame's render tab, or the render below |
| `v` | shows git's changes: the frame's diff tab, or the diff below; a commit's patch |

One script decides how everything opens, `sh/o`. Change it, and `o`,
fm's `o` key and the right click all change together.

## Two faces: typing and reading

**ed is where you type.** It is a modal editor in kakoune's style:
select first, then act. It keeps its own keys and never grows extra
modes (`cmd/ed/cheatsheet`).

**Everything else is a view, for reading.** fm's folder list, a file's
outline, the git diff and the git log are all views. They share one set
of reading keys, `g G j k / n N y`, so moving and searching feel the
same everywhere (`doc/design/keys:/One set for reading/`). Each kind of
view adds only a few keys of its own: fm its file actions, the diff `s`
to stage and `u` to unstage.

One rule keeps views simple: **a view never types text.** A key either
reads, hands the row to a verb, or does its action right there and
keeps the cursor on the result (`doc/design/lens:/the act rule/`).

## The frame: studio

studio lays the tools out together, in one tmux window or in sys's own
window:

```
┌──────────────┬────────────────────────────────────────┐
│ fm           │ source   render   diff   log   object  │
│              │                                        │
│ the folder   │ the file under fm's cursor,            │
│ you are in   │ seen one way per tab                   │
│              │                                        │
├──────────────┴────────────────────────────────────────┤
│ the panel: your shells, a tab each                    │
└───────────────────────────────────────────────────────┘
```

Move fm's cursor onto a file, and the right side shows it. The five
tabs are five ways to see that file:

- **source**: the file itself, in ed, where you type.
- **render**: the file as an outline of parts that fold. Prose reads
  like a page, a folder shows everything in it, and a note written as
  boxes and messages becomes a diagram.
- **diff**: what git has changed in the repository, like magit's
  status: untracked, unstaged, unmerged, staged and unpushed. The hunk
  or file under the cursor is lit, so you see what a key will take.
  `s` and `u` stage and unstage it, `E` edits a hunk before staging it,
  `d` throws it away (pressed twice), and `C`, `A` and `P` commit, amend
  and push. `R` reads git again.
- **log**: the commits, drawn as a graph like gitk, one row each; enter
  shows one with `git show`. On a file, only the commits that touched
  it, and enter shows the file's change alone.
- **object**: what can be done to it: its kind, as `c -k` says it, and
  the verbs of that kind, a row each, the first what a right click
  does, the delete among them, and a row to type a verb of your own;
  enter runs one, and one that deletes or moves asks first.

Tab moves between them. fm is where you start and come back to: right
on a file reads it in the render and runs nothing, `v` shows the diff,
and `e` edits, from fm or from a row of any tab. Esc goes back to
fm, and so does left once there is nothing left to fold; ed, where Esc
stops typing, is left with `q`. f1 shows one pane alone, and stays on as
you move. `q` in fm, twice, ends the frame.

The layout itself is a plain text file,
`cmd/studio/frame`; edit it to change the frame.

The frame runs in **tmux**, which sys borrows, or in **gio**, sys's own
window with its own terminals, so that sys can host itself. Both follow
one contract: the same layout, the same tab names, the same cur
(`doc/design/direction:/one contract, two hosts/`).

## Text with addresses

A note is a plain text file whose structure is its indentation, or its
Markdown headings and lists. That gives one tree of everything: from
the top of the repository, through folders and files, down to one item
inside a note. fm walks the folders, ed edits a file, and ol shows a
file's structure, so ed can stay a plain editor.

ol turns any thing into indented lines, each ending in its address. You
can see this yourself:

```
ol -p render README.md  # this file, as an outline, one part a line
ol -p diff .            # git's changes in this repository, as text
```

That is the one data shape in sys: **text with addresses**. A new kind
of thing to look at gets a new reader of this kind, never a new program
(`doc/design/lens:/The reader, by kind/`).

## Programs are trees of small files

sys's Go is written for tangle. Every program, and every shared package,
is a folder tree where **each file holds one Go declaration**, named for
its place: `cmd/ed/3-mode/06-normalmode/04-key/02-key.go` is normal
mode's key handler. A root file, `cmd/ed/_main.go`, pulls the pieces in
by name (`<<name>>`, or `<<others>>` for the rest), and tangle stitches
the tree into one Go file.

So you read a program in fm, a folder at a time, and edit it in ed, a
declaration at a time. The same tools you use for everything else are
the tools for reading sys itself. Tests stay plain Go, in a `test/`
folder beside the tree they test, as a user of it: `cmd/ol/test`,
`lib/tabs/test`. A package whose tests read its insides keeps them
beside its tangled file: outline, palette, tty and view.

## Programs talk in messages

A program and its view only pass plain data: what to show, and which key
was pressed. That is why the same view can be a terminal or a window,
and why any piece could run as its own process. A program says *what* it
shows, never how it should look
(`doc/design/view:/Kinds, never looks/`). cur and `m`'s history are
messages too: a verb and an address, kept in files. `doc/arch.md`
follows one click through the whole system, step by step.

## Where it is going

The goal is two faces over text with addresses: ed to type, and one
viewer to read everything. Later, fm and ol become that one viewer. The
road is in `doc/design/direction:/The target/`.

Plans live in `doc/todo/`, a folder tree of what comes next, in order,
so the order is the priority (`doc/design/todo`). You walk it in fm and
read it in ed.

## What is here

```
cmd/     the programs, a folder each
lib/     the packages they share
doc/     the writing: why, how, and what comes next
sh/      the scripts the keys and buttons run
tmux/    the tmux half: the mouse buttons
build    tangles and builds everything into bin/
fmt      formats the tree in place
```

### Programs, in `cmd/`

- **ed**: a modal editor in kakoune's style. `ed -f` edits whatever cur
  names, and follows it while nothing is unsaved.
- **fm**: a single-pane file manager with vim keys. It remembers the
  cursor in each folder, and hands work to your own tools. `fm -f`
  follows cur.
- **ol**: the viewer: the thing at cur as an outline, its git diff, its
  log, or what can be done to it. It is a tab in the frame, and runs
  alone in any terminal; `ol -p` prints the same thing once, as text.
- **studio**: the frame, as tmux panes or in gio's window.
- **gio**: sys's own desktop window, with terminals of its own
  (`cmd/gio/README`).
- **tangle**: stitches a tree of small files into one Go file.

### Shared packages, in `lib/`

- **outline**: the tree every view draws, and the readers that build it
- **view**: the tree drawn on a terminal, and the keys every view shares
- **palette**: the colours, by role, and a terminal's 16
- **tty**: the terminal layer: raw mode, escape codes, keys and clicks
- **vt**: a terminal emulator ported from st, for gio's window
- **watch**: tells a program when files change, which is how tools
  follow cur
- **state**: where a window's own files live: cur, ed's unsaved work
- **tabs**: what the tab words mean, the same in tmux and in gio
- **picture**: lays out a note of boxes and messages as a diagram

### Scripts, tmux and cheatsheets

`sh/` holds the scripts the keys and buttons run, mostly in rc, Plan
9's shell. `tmux/conf` is the tmux half: the mouse buttons, kept beside
the scripts they run. Each program keeps a cheatsheet beside it, such as
`cmd/ed/cheatsheet`: the idea behind the keys.

### Writing, in `doc/`

`doc/rule/` holds how the work is done, a rule a file; `doc/design/`
holds why sys is the way it is, and `doc/design/direction` says what
falls out of it on purpose. `doc/todo/` is the plan, and `doc/arch.md`
the whole system in one click.

A rule is a pass over the work, for a person or an agent: take each
thing it is about, test it, fix what fails, and go round again until
nothing changes. `doc/rule/layout/order:/as a pass/` is one written out.

## Build

```
./build  everything, into bin/
check    every check: tests, addresses, tangled files
```

Put `bin/` on your PATH and that is the whole environment: the programs
and the scripts they call, in one place, with no install step and no
configuration.
