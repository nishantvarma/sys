# sys: user interfaces for programming

sys is a file manager (fm), an editor (ed), viewers (ol) and terminals on one desk. `fr` opens it, and says what runs there. You, your scripts and an AI agent work there by the same means: **what you can see, you can say.**

```
╭─────╮                                           ╭─────────────────────╮
│ you ├──────── a click, a key ──╮  ╭────────╮ ╭─▶│ this: what you mean ├─╮  ╭───────────╮
╰─────╯                          ╰─▶│        ├─╯  ╰─────────────────────╯ ╰─▶│  fm, ed,  │
                                    │ a verb │                               │   ol and  │
╭────────────────────╮           ╭─▶│        ├─╮  ╭────────────────────╮  ╭─▶│ terminals │
│ a script, an agent ├── a word ─╯  ╰────────╯ ╰─▶│ desk: what you see ├──╯  ╰───────────╯
╰────────────────────╯                            ╰────────────────────╯
```

What you see there, `r` reads back. So you can point at a paragraph and have an agent improve it in place:

```
r this | claude -p 'improve this' | p this
```

## Language-oriented programming

**Each part of sys is a small language, and a program only reads and writes that.** So the mouse, a script and an agent need no interfaces of their own: they say the same sentences.

```
an address    doc/design/mouse.md:3     which thing
a sentence    c doc/design/mouse.md:3   what to do with it
a desk        view  = edit | read       how it is shown
```

One case shows all three: grep printed that address, you clicked it, and every tool went there.

```
┌──────────────┐ ┌─────────────────────────────────────────────────────┐
│ fm           │ │ view  edit  read  diff  hist  info                  │
│ doc / design │ │ # mouse: acme's three buttons, said in sys's verbs  │
│ ❯ mouse.md   │ │ ❯ **A button means one thing in every tab**: the s… │
│              │ └─────────────────────────────────────────────────────┘
│              │ ┌─────────────────────────────────────────────────────┐
│              │ │ shell  1  +                                         │
│              │ │ $ grep -rn 'one thing in every tab' doc/design      │
│              │ │ doc/design/mouse.md:3:**A button means one thing i… │
└──────────────┘ └─────────────────────────────────────────────────────┘
  fm  view  shell                                 term  fm  keys  desk
```

### An address

It is plain text, where and then what, as most tools print it. A few words stand for one:

```
doc/design/mouse.md:3    a line, or without :3 the file
HEAD                     a commit
%2                       a terminal, or a view, %read

this                     what you pointed at last
these                    the rows you chose in fm
-                        where you were before
gone                     what you last removed or replaced, as it was
desk                     the text that the screen is drawn from
```

### A sentence

It is a verb and an address. **A verb is one letter**, which means the same for every address: `X` takes out a line, removes a file and closes a terminal.

```
point    c select, m mark
read     r read, d diff, h hist, i info, o open,
         f files by name, s files by what is in them
put      p put, e edit, t create, y copy, x move, X remove
```

A left click says `c`, a right one `o`, and in fm and every view the letters are keys. Only ed has its own, because there letters type.

### Programmability: a script or an agent can do it too

**The shell joins the verbs**, for a verb takes an address and prints one:

```
e $(f review.md)              the file that f finds, in ed
s TODO | p these              all that s finds, to walk through with ]
s TODO plan.md | X            every line that s finds there, removed
```

**What a verb shows you, it prints into a pipe**, so an agent needs no more than this:

```
c                    what you are on
r this               its text, or what you have selected
r desk               what each group shows, and how they stand
fr names             all that runs, and how you see it
r %2                 what terminal 2 has said
p this               what is piped in takes its place
echo make | p %2     make runs in terminal 2
```

Other tools needn't know sys: what prints `file:line` can be clicked, and what takes a name takes `$(c)`, as in `git add $(c)`.

### A desk

It is a text, a line a group and under it a line a tab. What your hand does is written there, and what you write there is seen: `= edit | read` on the line of view shows the two side by side.

## Start

sys runs on Linux, under X11.

1. `./install` gets what apt has, builds into `bin/`, and names what you get by hand, above all plan9port, whose shell runs the verbs. Under GNOME, `misc/gnome` gives the window its icon.
2. Put `bin/` on your PATH, where the tools find each other.
3. For the mouse in tmux, add the lines in `doc/usage.md:/## tmux: without/` to your tmux.conf.
4. `fr` opens a desk: in tmux in a new window there, else in a window of its own.
5. In its terminal, run the grep above, and click what it prints.

In any program, `?` lists the keys.

## Change it: edit the source, there are no settings

Keys, colours and the programs it starts are Go values and short scripts. Edit a few lines, run `./build`, start the program again. A new command is a new script in `sh/`.

**The source is written to be read, after literate programming.** A program is a tree of small files, one declaration each, in the order that you would read them, and tangle makes one file of them, for the compiler. So you read sys in sys: fm walks it by folders, and ed opens one declaration. The other half, prose that opens its code, is only beginning.

## The parts

- [usage](doc/usage.md): how to use sys. Read its first four parts now.

Why each part of the chart is so, from your hand to the screen:

- [mouse](doc/design/mouse.md): three buttons, each a verb, and which word a click takes.
- [keys](doc/design/keys.md): one set to edit by, and one to read by.
- [language](doc/design/language.md): the whole of it on one page: addresses, verbs, the desk, and what always holds.
- [words](doc/design/words.md): why each word of the language is so.
- [state](doc/design/state.md): what the tools share, a file each.
- [desk](lib/desk/README.md): the text that the screen is drawn from, and how it is poured.
- [wm](cmd/wm/README.md): sys's own window: how it shows a desk, the eye and the hand.
- [fm](cmd/fm): the file manager; the row you are on is this.
- [ed](cmd/ed/README.md): the editor, whose commands all act on one selection.
- [ol](cmd/ol/README.md): the viewer: a thing's parts, its diff, its history, and what can be done to it.
- [view](doc/design/view.md): how a program says what to show, and a view how it looks.

What holds for the whole:

- [direction](doc/design/direction.md): what a change is checked against, and the note of each layer.
- [architecture](doc/arch.md): the click of the case, followed through the code, and the folders.
- [rules](doc/rule): how the work is done, a rule a file.

## Thanks

- **Freenode**, **Stack Overflow**: people who helped and taught.
- **Forth**, **Oberon**, **Plan 9**: the inspiration.
- **suckless** community: tools that do one thing and do it well; vt is a port of st.
- **archive.org**: the open library.
