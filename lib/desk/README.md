# desk: one text that the screen is drawn from

**A desk is one text, which says what runs and where it stands, and the screen is drawn from it.** So a drag, a key, a word of fr and a line typed in ed come to the same thing, an edit of that text, and what your hand does a script can do. fm, ed and ol run on a desk as they do alone, and none of them knows it: what one wants of it, it asks fr for by a name, as you would.

This page says why the desk is so, in whatever host it shows. How to use one, and how its text is written, is in `doc/usage.md:/## The desk/`.

## What a desk is

```
tab      one thing that runs, or shows
group    a name with tabs under it: a frame on the screen, with one tag, the
         row of its names
desk     the outermost group, whose tag is the bottom row
shape    how the tabs of a group stand: a | b side by side, a / b one above
         the other, and _>80+ as many as fit
kind     a pattern: a group that fits it has the names under it too
```

**What is said of a group holds at any depth**, for a tab may be a group again, and the desk is only the outermost one. So tab, group and desk are one type (`lib/desk/3-lay/01-spot.go`). One thing only the desk has: groups that your hand placed.

One case runs through this page, the desk that every window begins as, with fm's cursor on doc/design/mouse.md.

```
= work
fm
view    = read
  edit  ed
  read  ol read
  diff  ol diff
  hist  ol hist
  info  ol info
shell
  1     $SHELL
```

```
┌──────────────┐ ┌────────────────────────────────────────────────┐
│ fm           │ │ view  edit  read  diff  hist  info             │
│ doc / design │ │ # mouse: acme's three buttons, said in sys's … │
│ ❯ mouse.md   │ │                                                │
│              │ └────────────────────────────────────────────────┘
│              │ ┌────────────────────────────────────────────────┐
│              │ │ shell  1  +                                    │
│              │ │ $                                              │
└──────────────┘ └────────────────────────────────────────────────┘
  fm  view  shell                           term  fm  keys  desk
```

## Its text

- Two blanks part the fields of a line, so a name, a path and a sentence may each have single ones.
- What s and f print, plan.md:3: words, is a line too, so the hits of a search are a desk.
- The first word says what a text is: a program on your PATH is run, and so is $SHELL, and anything else is an address (`lib/desk/1-text/21-sentence.go`). So plan.md alone is a group, and shows that file.
- A line that nothing changed is written as it was read, byte for byte, so your own order, blanks and notes stay.

**A kind says once what many groups have**, so that your text need not (`cmd/fr/names`). A group of an address has edit, read, diff, hist and info, one with a terminal has +, which starts another, and each has –, ⛶ and ×, which say fr away, fr full and fr close. The desk has a kind too: term, fm, keys and desk, at the right end of the bottom row. So a new sign on a tag is a line of that text, and no code: at the right end if every group has it, else after the names.

A kind has a shape as well, for a group that says none. An address shows read, and terminals are _>80+, for a line of code has 80 letters.

## How it is poured

**One function pours groups into the desk and tabs into a group**, and calls itself for a group in a group (`lib/desk/3-lay/12-inside.go`). So two views side by side, a column of terminals and one thing at a time are no modes, but shapes.

- A word of a shape is the name that it says, and each _ takes the next name that no word says. The last _ takes all that are left, and there they wait, for a place shows the first of its names that is not away (`lib/desk/3-lay/14-fill.go`).
- A part has two numbers, a pull on what is free and a least: _ is 1 and 1, _*2 pulls twice, _:25 is 25 and pulls nothing, and _>60 pulls and is 60 at the least. So one loop shares any room (`lib/desk/2-shape/14-divide.go`).
- A + is the same part again, as often as there are names for it and room for its least (`lib/desk/2-shape/13-fit.go`). What has no room is not marked in the text, for it follows from the room, and in a wider one it shows.
- The desk keeps a margin and its bottom row, whatever shows, so nothing moves but what takes the room of a group that goes away.
- A group that your hand placed lies over the others, which close up under it. It is moved, and cut if it must be, to stand in the room, but its line keeps the place that you gave it, for a larger window.
- Three letters part two that stand side by side, and a row two above one another, so that the line around each has air on both sides. tmux draws its borders itself, and has one letter.
- A group has one tag over all that it shows, so its names stand in one row, however many terminals are under it.

## What an edit does

Each of these is done to the text above:

```
press diff on view's tag    view  = diff
fr show 'edit | read'       view  = edit | read
press ⛶ on view's tag       view  +  = read
press – on shell's          shell  -
drag shell by its tag       shell  32,20 128x12
press its tag, right        shell, and it is among the others again
drag diff off view's tag    diff  32,9 64x12  ol diff, the last line of all
drop it on shell's tag        diff  ol diff, the last line under shell;
                              and so say x %diff desk, x %diff %shell
drag fm's edge to the right = _*41 | (_*2 / (_>80+))*118, for work
press ` c                     1  -  $SHELL
                              2  $SHELL, for only one of 80 letters fits
press × on shell's tag      the line of 1 is gone, and shell's with it
```

**One function does each word that changes a desk**, for a click and a key say one too, and so a word means the same in both hosts (`lib/desk/4-edit/20-do.go`).

- To take a tab out, to put it into another group and to lay a group loose is one edit: a line goes from one list to the end of another, and its program goes on (`lib/desk/4-edit/23-move.go`). Where its name is taken there it is fm.2, as gone has a second plan.md, and one called by a number has the first that is free.
- What you ask for shows. On the desk, and in a shape with a +, one in its place is put away for it, the one that had your keys longest ago, and is back as the other goes. Any other shape gives way to that name alone, and where it was one name too, that is back as the other is closed, made loose or moved (`lib/desk/4-edit/16-show.go`, `lib/desk/4-edit/08-back.go`).
- What comes or goes by itself never costs the tab with your keys its place: where it would, it comes away, or what it had put away stays so (`lib/desk/4-edit/35-spares.go`).
- A new terminal is a tab where terminals are, for that is what you look for beside another, and a group of its own only where there is none.
- fm, keys and desk, in the bottom row, get a line as you press them, where they have none. Then each is a group like any other, yours to change or close.
- A text of your own that is wrong is kept as you wrote it, and the groups stay as they were till you mend it.

## What runs

**A program is its line's.** You may give the line another name or another group, and the program goes on there, in sight or not (`lib/desk/5-run/15-heirs.go`).

- It starts as its name is first shown, pressed or added, so the names of a kind cost nothing till you use them. Its folder is the one that the desk was opened on, or in tmux that of the pane it is asked from.
- A press starts it out of sight, and shows it with the first thing that it says. So – and +, which say nothing, leave in the group what was there.
- It is told what it is: $FR is its path, the group and the name, view/read, and $card is what a name of a kind acts on, the address of its group, or else the tab that shows there, %1. A terminal gets no $FR, for what you start there is no tab.
- As its line goes, or its host, it ends with all that it runs, as when a terminal closes (`lib/desk/5-run/06-command.go`).
- One that ends by itself leaves its name, with what it said last, for you to read. A shell of yours takes its line along.
- A line may have the number of a window for what it runs, `zathura  0x2c00007`. It starts nothing, for that runs already, and the number is an address as its name is (`lib/desk/1-text/28-window.go`, `lib/desk/4-edit/34-come.go`).
- The desk ends with the first group that is itself fm, ed or ol, as by q in fm. But while ed holds work unsaved it stays, for that end was a crash.

## What always holds

```
edit     the other lines stay as they were. A word whose text would not read
         back as it was meant, or cannot be laid, writes nothing; and of two
         words said at once neither loses what the other wrote. p desk puts
         a whole text, over what came since you read it, but in its turn too,
         and it refuses one that cannot be laid
divide   the places and the edges between them are the room, and none is
         less than a letter by two rows
depth    a group lays its tabs in its place as a desk would lay its groups
         in a room of that size, but for the tag
show     that name shows, and only those before it in its place are put away
drag     the edge is where you let it go, and what is away keeps its share
keep     a change ends a program only if its line went, or runs another
```

`lib/desk/test` holds them for the text, and `cmd/wm/test` and `cmd/fr/test` for each host.

## Two hosts, one text

Both hosts read the same text and lay it by the code above. **sys's window is the full one**, and how it shows a desk, and what your hand and your keys do there, is in `cmd/wm/README.md:/## The desk, in the window/`. **tmux is a smaller one**, which shows what it can at a small cost (`doc/usage.md:/### In tmux/`):

```
                  tmux                             sys's window
a group           a pane, for one of its tabs      a place that it draws
its tag           the border over the pane         its first row
out of sight      in a session of the desk's own   kept by the window
a terminal        a pane                           its own, `lib/vt`
another's window  none                             in its tab, by $WINDOWID
a text you save   read by the next word of fr      heard, and followed
a word of fr      done by fr, which ends           a line on its socket
```

- In tmux no process of fr stays. Each word reads the text, changes it and tells tmux what is other than it was, by one command, so that it is drawn once (`cmd/fr/1-tmux/04-pour/02-pour.go`).
- A bare fr opens a desk in the host that you are in, for one in tmux would open where nobody looks.
- When a desk of tmux's ends, a terminal in which a program runs stays, in a window of its own.
