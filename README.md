# sys: user interfaces for programming

sys is a file manager, an editor, viewers and terminals in one frame, built on a few standard primitives for interaction and interoperability. Its aim is that you, your scripts and an AI agent work on one screen, by the same means.

**What you can see, you can say.** What your hand does, a program can do. What you are on, it can see and change:

```mermaid
flowchart LR
  you -->|point| this
  this -->|you see it| you
  this -->|r this| agent[a script, an agent]
  agent -->|p this| this
```

Point at a line, and it becomes `this`, the one thing that every tool shares. So you can tell an agent to fix this: `r this` reads what you mean, `p this` puts the answer in its place, and you see it there. In one line:

```
r this | claude -p 'improve this' | p this
```

## The interfaces: a frame, laid out like an IDE

One case runs through this page: grep printed an address, `doc/design/mouse.md:3`, and you clicked it.

```
┌──────────────┬───────────────────────────────────────────────────┐
│ doc / design │ edit  render  diff  history  inspect              │
│   lens.md    │ # mouse: acme's three buttons, said in sys's ver… │
│ ❯ mouse.md   │                                                   │
│   speed.md   │ ❯ **A button means one thing in every pane**: th… │
├──────────────┴───────────────────────────────────────────────────┤
│ $ grep -rn 'one thing in every pane' doc/design                  │
│ doc/design/mouse.md:3:**A button means one thing in every pane*… │
└──────────────────────────────────────────────────────────────────┘
```

- **fm**, at the left, is the file manager: it went to the file.
- **ed**, in the edit tab, is the editor: it went to the line. It is the one tool you write in.
- **ol**, in the other tabs, is the viewer: what the file says, what changed in it, its commits, and what can be done to it.
- **fr** is the frame around them and your terminals, in tmux or in a window of its own.

## The primitives: a noun, a verb, and the shell

**A noun is an address**, plain text that says where and then what. A few words stand for one:

```
doc/design/mouse.md:3    a line; without the :3, the file
HEAD                     a commit
%10                      a terminal; a view has a name too, %render

this                     what you pointed at last
these                    the rows you chose in fm
-                        where you were before
gone                     what you last removed or replaced, as it was
```

**A verb is one letter**, and it means the same for every noun: `X` takes out a line, removes a file and closes a terminal.

```
point    c select, m mark
read     r read, d diff, h history, i inspect, o open
put      p put, e edit, t create, y copy, x move, X remove
find     f files by name, s files by what is in them
```

**The shell joins them.** A verb takes an address and prints one, so one sentence fits into the next, by a pipe or by `$( )`:

```
d                             what changed in this
e $(f review.md)              the file that f finds, in ed
s TODO | p these              all that s finds, to walk through with ]
s TODO plan.md | X            every line that s finds there, removed
r gone/plan.md | p plan.md    and put back, as it was
```

## Interaction: a click, a key and a word say the same

```
by hand         typed       what comes of it
left click      c           it becomes this, and every tool goes there
right click     o           it opens, and your keys go there
middle click    p %panel    its name goes to the terminal below
the key d       d           you see what changed in it
```

Typed, the noun follows: `c doc/design/mouse.md:3` is the click of the case. The buttons mean this in every pane, and the letters are keys in fm and in every view. Only ed has keys of its own, because there letters type.

## Interoperability: a script or an agent can do it too

**What a verb shows you, it prints into a pipe.** So a program reads what you see, and what it pipes into `p` lands where you see it. An agent has to know no more than this:

```
c                    what you are on; c -a, with its lines
r this               its text, or what you have selected
fr tab               every tab: its name, and what runs in it
r %render            what that view shows you
r %10                what terminal 10 has said
p this               what is piped in takes its place
echo make | p %10    make runs in terminal 10
```

No other tool has to know sys: what prints `file:line` can be clicked, and what takes a name can be given `$(c)`, as in `git add $(c)`.

## Change it: edit the source, there are no settings

Keys, colours and the programs it starts are plain Go values and short scripts. You edit a few lines, run `./build` and start the program again (`doc/usage.md:/## Change it/`). A new command is a new script in `sh/`.

It is kept small enough for that. The yardsticks are Plan 9, for its mouse, its addresses and its plain text, and Oberon, for a whole system that one person can understand.

## Start

sys runs on Linux, under X11.

1. `./install` gets what apt has, builds into `bin/`, and names what you get by hand. The one you cannot do without is plan9port, whose shell runs the verbs.
2. Put `bin/` on your PATH, because the tools find each other by name.
3. For the mouse in tmux, add the lines in `doc/usage.md:/## tmux: outside/` to your tmux.conf.
4. `fr` opens the frame: in tmux around your shell, else in a window of its own.
5. In its terminal, which f12 shows, run the grep above and click the address it prints.

In any program, `?` lists its keys.

## Read on

```
doc/usage.md    how to use it: its first four parts now, the rest when you
                look something up
doc/arch.md     how it is made: the click of the case, through the whole
                system, and the folders
doc/design/     why it is as it is, a note a subject; direction.md is first
doc/rule/       how the work is done, a rule a file
```

## Thanks

- **Freenode**, **Stack Overflow**: help, freely given.
- **Plan 9**, **Oberon**: the inspiration.
- **suckless** community: modular tools, yours to change; the window's terminal is st, ported to Go.
- **archive.org**: a library, free and open to all.
