# sys

sys is a small working environment for programming in a terminal: a
modal editor, a file manager, and a frame that lays them out beside your
shells, in tmux or in a window of its own. It is built to be read and
changed, not configured. There is no configuration format: keybindings,
colours and the programs it starts are ordinary Go values and short
scripts, so changing how something behaves means editing a few lines and
rebuilding. The one choice made at run time is the palette:
`studio -w -l` opens the window light, in acme's colours, its programs
with it, and dark is the rest; in tmux the ground is your terminal's.

It follows the suckless and Plan 9 traditions: small programs, plain
text between them, and work handed to your shell and your own tools
rather than built in again.

## Try it

```
./build      # the programs and scripts, into bin/
.bin/studio  # inside tmux: the frame, around this shell
```

The mouse needs sys's tmux bindings. Add this line to your tmux.conf:

```
source-file ~/src/sys/tmux/conf
```

## cur: one current thing, shared by every tool

Every tool in sys shares one current thing, called cur. It is a file or
a folder, often with a line number, written as an address such as
`design/mouse:3`. There is one cur per tmux window, so the editor, the
file manager and the shells in a window all mean the same thing by
"this".

Pointing at something makes it cur: a click on a word, fm's cursor as
it moves, ed when it saves. Programs started with -f follow cur, so
`ed -f` and `fm -f` go wherever anything points.

The example this README carries through is a search hit. Say you run
grep in a shell:

```
$ grep -rn 'one thing in every pane' design
design/mouse:3:A button means one thing in every pane: the shell's, ed's and fm's.
```

The hit, `design/mouse:3`, is an address: line 3 of the file
`design/mouse`.

## Verbs: short commands that act on cur

Give a verb no argument and it acts on cur:

- c prints cur; given text, it makes that text cur.
- o opens cur by its kind: a folder in fm, a text file in ed, a PDF, an
  image or a video in its viewer. It unpacks an archive, and it runs a
  script or a program.
- e edits cur in ed, at its line.
- m lists the places you have been, in every window, newest first, each
  with the verb last used on it. Picking a line does that again, so no
  view needs a back key.

With the hit as cur:

```
e                  # ed opens design/mouse at line 3
git add `{c}       # any other tool takes cur by substitution, in rc
git add $(c)       # the same in bash
m                  # e /home/you/src/sys/design/mouse:3, then older places
c `{m 1}           # back: the place before becomes cur
```

Before anything is said, cur is the folder you are in, so o alone opens
it in fm, beside the shell, and q closes it again. One script, `sh/o`,
decides how everything opens, so editing it changes o, fm's o key and
the right click alike.

o runs a script or a program rather than opening it, in a terminal below
that waits for Return when it ends, so you can read what it printed. m
keeps the line as o, so picking it again runs it again.

## The mouse: three buttons, one meaning each

The mouse works as in acme, Plan 9's editor: each button means one
thing, in every pane, the shell's, ed's and fm's.

- Left click selects. The word under the pointer becomes cur, and every
  view that follows cur goes there. The keyboard stays where it was.
- Right click opens. What the word names opens, and the keyboard goes
  with it.
- Middle click hands the word to your shell. It is pasted at the prompt,
  and nothing runs until you press Return.

With the grep hit on screen, a left click on `design/mouse:3` makes it
cur: ed shows line 3, fm moves onto design/mouse, and you can keep
typing in the shell. A right click opens ed at line 3, and your typing
goes to ed. A middle click pastes the file's full path at the prompt,
after whatever is typed there: type `wc -l`, middle-click, press Return,
and you have counted its lines.

A right click also opens a link in the browser, and a commit hash with
git show. What a viewer of its own shows, a PDF or a video, opens there
and cur stays, so the frame keeps its place; a text or a folder becomes
cur, and the frame goes there. In fm a right click is enter, so clicking a script's row runs
it, as o does. In text a right click never runs anything: if the word
names a script, ed shows it, because text on the screen is something to
read, not a command (`design/mouse`).

## The frame: studio

studio lays the tools out together in one tmux window, or in sys's own
window, gio. That layout is the frame:

```
┌──────────────┬────────────────────────────────────────┐
│ fm           │ source   render   diff                 │
│              │                                        │
│ the folder   │ the lens view: the file under fm's     │
│ you are in   │ cursor, seen one way per tab           │
│              │                                        │
├──────────────┴────────────────────────────────────────┤
│ the panel: your shells, a tab each                    │
└───────────────────────────────────────────────────────┘
```

fm and ed both follow cur, so moving fm's cursor onto a file shows it on
the right, and a click on the grep hit moves both. A lens is one way of
seeing a file, and the lens view's three tabs are three lenses on the
file under fm's cursor:

- source — the file as written, in ed, where you type.
- render — the file set out for reading, as parts that fold, all open
  to start. Prose is laid out like a page, and a folder reads as all it
  holds; a note written as parts and the messages between them becomes
  a picture, a diagram of boxes and arrows.
- diff — what changed since the last commit.

Tab steps through them. Each pane and tab has a name, which is how a
program reaches it: `studio send shell make` runs make in the shell, and
`studio read shell` reads what it printed. The layout is itself a note,
`studio/frame`, so changing it means editing that file. q in fm ends the
frame, asking first if ed has unsaved work. The frame's keys are in
`studio/cheatsheet`.

## Notes are outlines

A note is a plain text file whose structure is its indentation, or its
Markdown headings and bullets. That makes one tree of everything: from
the top of the repository, through folders and files, down to a single
item inside a note. fm walks the folders, ed edits a file, and the lens
shows a file's structure, so ed can stay a plain editor (`design/lens`).

Open a folder and the lens reads all of it as one document, its README
first (`studio/4-lens/33-listed`). ed uses the structure in one place:
its = key refills the paragraphs the selection touches, moving only the
line breaks that don't change how the note reads (`outline/reflow.go`).

## Programs are trees of small files

sys's programs are written for tangle, a literate-programming tool with
no markup. A program is a folder tree, and each file holds one Go
declaration, a chunk, named for its place:
`ed/3-mode/06-normalmode/04-key/02-key.go` is normal mode's key handler.
Each program's root, `@main.go`, pulls chunks in by name, `<<name>>` for
one and `<<others>>` for the rest in folder order, and tangle stitches
the tree into a single `main.go`. A chunk's name is its path, and any
unique ending of it will do, so normalmode/key and insertmode/key live
side by side under `ed/3-mode`.

You read a program in fm, a folder at a time, and edit it in ed, a
declaration at a time. tangle, fm, ed, studio and gio are written this way;
the shared packages are plain Go.

## Programs talk in messages

A program and its view, and one program and another, only ever pass
messages: plain data that can travel over a channel, a pipe or a socket.
That is why the same view can be a terminal, a window or a web page, and
why any piece could run as its own process. A program says what it
shows, never how it should look (`design/view:/Kinds, never looks/`).
cur and m's log are messages too: a verb and an address, passed through
files. arch.md follows one click through the whole system, hop by hop.

## Where work starts: todo

A todo is a folder tree of what you mean to do, in the order you will do
it, so the order is the priority (`design/todo`).

```
todo        # the walk: what comes next, a line each, in order
todo -w     # write its page
todo -c     # write the pages, then check each
```

The page and the walk are views of the folders, so neither is ever
edited by hand.

## The larger plan

`design/studio` is where this is going: a thing is a file or a folder, a
lens shows it, an id joins the lenses, the page in the browser is for
reading and the terminal for acting. `medium/` is the page side:
`medium/page.html` is the one page every lens is drawn on, `medium/page`
holds the renderers that make it from a note, a folder, a Python file or
a diff, and the shelf, `medium/shelf.html`, is where you read them.

## What is here

### Programs

- ed — a modal editor in kakoune's style: select first, then act on the
  selection. ed -f edits whatever cur names, and follows it while
  nothing is unsaved.
- fm — a single-pane file manager with vim keys. It remembers the cursor
  in each folder, and hands work to your own tools instead of
  re-implementing them. fm -f follows cur.
- studio — the frame, laid out as tmux panes or as a web page.
- gio — the same views in a desktop window, drawn with the gio toolkit,
  with terminals of its own. It is a separate Go module, so that sys
  takes on neither gio's toolkit nor cgo, and ./build runs its build,
  `gio/build`, last.
- tangle — stitches a program's tree of chunks into one main.go.

These are what is built so far. Anything else that earns its keep, a
window manager say, can join the same way: small, and hardcoded like the
rest. gio has notes of its own in `gio/README`.

### Shared packages

- outline — the tree every view draws, the readers that build it from a
  file or a folder, and what a click in text names
- view — the tree drawn on a terminal: fm's rows, the lens's render, and
  the tab line over a pane
- palette — the colours sys draws with: each role's colour, as the
  views name them, and a terminal's 16
- tty — the terminal layer: raw mode, escape codes, key and click
  decoding, line input
- vt — a terminal emulator ported from st, so gio's window can run shells
- watch — says when files in a folder change, which is how a program
  follows cur
- state — where a window's own files live: cur, ed's unsaved work, and
  the socket studio asks gio's window on
- tabs — what the words that turn a pane's tabs mean, the same in tmux
  and in gio
- picture — lays out a note written as parts and messages as a diagram:
  SVG on a page, characters on a terminal

How each kind of file is read into a tree is in
`design/lens:/The reader, by kind/`.

### Scripts and tmux

`sh/` holds the scripts the keys and buttons run; `ls sh` lists them,
and ./build copies them into bin/ beside the programs. Most are written
in rc, Plan 9's shell, but the Go code only runs them by name: rewrite
one in POSIX sh and nothing notices.

`tmux/conf` is the tmux half: the three mouse buttons, and where new
panes go. It sits next to the scripts it runs, so that a binding and its
script can't drift apart. spawn, the script that starts a program in a
terminal of its own, asks for a pane and never says where; where it goes
is one line of tmux (`tmux/conf:/main-vertical/`). Your tmux.conf loads
it with the line under Try it, and everything else about tmux stays
yours.

### Cheatsheets

ed, fm, studio and tmux each keep a cheatsheet beside them:
`ed/cheatsheet`, `fm/cheatsheet`, `studio/cheatsheet` and
`tmux/cheatsheet`. Each holds the model behind the keys, the half no key
table can generate.

## Rules

`rule/` is how the work is done: one rule per file, the file's name is
the rule, and a body only where the name is not enough. It is a tree
like everything else, so read it in fm. No program reads it; the rules
came first, and the programs are what came of applying them.

- general — simple, terse, symmetry, naming, root, and more on thinking
  and writing
- programming — decomposition, dry, stateless, module order
- layout — how a file is laid out: sections, order, indent, line width
- learning — topdown, spacing, interleaving, connections
- debugging — reproduce, bisection
- ai — how to work with an assistant, in numbered order

## Left out on purpose

- ed has no marks, no named registers and no ex command line, and a
  count only repeats a key.
- There is no syntax highlighting.
- fm has no preview pane and no sort modes.
- tangle never turns a main.go back into chunks.

The tree is the source; for the rest, there is your shell and your own
tools.

## Dependencies

Plan 9 is the foundation: rc is the shell fm shells out to and the
language of most scripts, and page, Plan 9's image viewer, is one of o's
openers. None of it is load-bearing for the Go code.

- rc — fm's shell, and the language of most of sh/
- st — the terminal spawn opens when there is no tmux
- tmux, wmctrl — panes and windows for spawn, and gio's full screen
- xclip — X's selections: copy and paste in fm and ed, and what tmux's
  copy mode selects
- xdotool — moves the pointer to the pane that has the keyboard, in tmux
  and in gio's window
- fzy, fd, rg — fuzzy picking and search, behind f, s and fm's pickers
- zoxide — the folder history behind fm's z
- git, tree — v's commit flow, and outline browsing
- gitk — fm's git key, and one of v's shortcuts
- ruff — the linter and formatter behind lint and fm's F
- node — prettier for ./fmt, through npx, and the browser checks under
  medium/
- python3 — medium/page/diff, which makes a page from a diff
- copilot — the assistant fm's a key starts
- zathura, mpv, mocp, foliate, xchm, microsoft-edge — o's openers, by
  file type, and the browser for links

## Build

```
./build            everything, into bin/
./build fm ed      only the programs named
gio/build          the desktop window alone; ./build runs it last, for
                   it needs cgo, and the rest is built without it
./fmt              gofmt the tree, a program's chunks too; prettier
                   the .html and .mjs files
check              every check the tree ships, its tests among them
```

Put bin/ on your PATH and that is the whole environment: the programs
and the scripts they call, in one place, with no install step and no
configuration.

Each program is tangled, vetted and compiled. tangle must exist before
it can tangle anything, so the repository keeps its main.go, and ./build
makes bin/tangle from it when there is none. Go's own tools read only
the tangled main.go, never the chunks, so `go vet ./...` and gopls
stumble on the tree; ./build runs `go vet main.go` in each program's
folder instead. A `<<name>>` that names no chunk stops the tangle.
