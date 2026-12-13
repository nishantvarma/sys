# usage: how to work in sys

Read the first four parts once, in order. The rest is for looking up: a part for each program, its keys in tables. In any program, ? lists its keys too.

What is here works today. Why each thing is as it is, is in `doc/design`.

## Start

Type fr in a project's folder. In tmux the frame opens around your shell, or in a new tmux window if that shell has company; anywhere else it opens in a window of its own.

```
fr                  the frame, here
fr -w [thing]       in the window, opened at thing; one that runs is reused
fr -w -l [thing]    the same in light colours, if no window runs yet
```

```
┌──────────────┬────────────────────────────────────────┐
│ fm           │ edit  render  diff  history  inspect   │
│ your files   │ the file fm is on, seen one way a tab  │
├──────────────┴────────────────────────────────────────┤
│ the panel: your terminals, a tab each                 │
└───────────────────────────────────────────────────────┘
```

You start in fm. j and k move over the files, and the right side shows the one you are on. These five moves are enough to begin with:

```
right    on a file: read it, and run nothing
e        edit it, in ed
esc      back to fm; from ed, esc and then q
Tab      on the right: the tab shown before, and back again
f12      hide or show the terminals
```

The window starts with its terminals hidden. q in fm, then y, ends the frame.

Save with ctrl-s in ed. Closing the window, or ed's own tab, does not ask, and q in fm does: where it says discard unsaved, y ends the frame. Either way what was unsaved is then in gone, by the file's name, and you can take it back (`doc/usage.md:/What you remove, replace or discard/`).

## This: the thing you mean

Every tool shares one current thing, called this: a file, a folder, a line, a commit or a url. You point at something, and every tool goes there. Moving in fm points, a click points, and so does a word you type. Each tmux window has a this of its own, and sys's window has one.

It is written as an address, plain text that says where and then what:

```
README.md         a file
doc/design        a folder
README.md:21      a line
HEAD              a commit; kept as its hash, with its repository
https://go.dev    a url
```

So the output of grep, git or a compiler is full of things to click.

## The mouse: three buttons

A button means the same in every pane.

```
left      select it: every tool goes there, and nothing runs
right     open it, by its kind
middle    put it in the terminal below: a shell waits for your Return, and a
          program you talk to runs it
```

Say you search in a terminal:

```
$ grep -rn 'one thing in every pane' doc/design
doc/design/mouse.md:3:A button means one thing in every pane: ...
```

- Left click the address. ed shows line 3, fm stands on the file, and your keys stay in the terminal.
- Right click it, and your keys go to ed too, on line 3. A url opens in the browser, a commit in git show, a PDF in its viewer, a Markdown file, named with no line, in the render, where e is its source, and %10 is the terminal of that name.
- Type wc -l, middle click it, and press Return: its lines are counted.
- Middle click a folder at an empty prompt, and press Return: the shell goes there, if it is a bash with shopt -s autocd.

A right click is o everywhere: on a program's name it runs it, in a terminal below that holds what it printed, and on an archive it unpacks it. To read a script and not run it, right click a line of it, build:1, or left click it and look at ed.

In a terminal of the window, the word you left click has a blue line under it once it is this, until your next key or click. Where a program there takes the mouse for itself, hold shift.

To copy, there are two places, and selecting in a terminal fills both:

```
select       drag, or click twice for the word, three times for the line;
             shift and a middle click pastes it
copy         select in a terminal, ctrl-c in ed; ctrl-v pastes in ed,
             ctrl-shift-v in a terminal
from text    echo -n text | xclip -selection clipboard
```

In ed, two clicks on a bracket or a quote select all that the pair holds. A row of fm or of a view has no text to select, and two clicks open it, as a right one does.

Inside a selection, in ed or in a terminal of the window, a right or a middle click takes all of it, and in the terminal ctrl-shift-c copies it again.

The top line of fm and of each view is there to click too. Left click a folder in it, and that folder is this: the view shows it, and fm stands on its row. Right click it, and it opens in fm. At the line's right end, - README.md:21 takes you back to where you were, and is there only while that place is.

## The verbs: one letter each

A verb has one letter, and it is the same at a prompt and as a key in fm, the render, the diff, the history and inspect. At a prompt you type it with a name, r README.md; as a key it acts on the row you are on. ed is for typing, so it has keys of its own.

```
     verb      what it does                       fm     the views  ed
c    select    make it this; alone, print this    c      c          any move
m    mark      keep it in marks, for later        m      m
r    read      show what is in it                 r      r
d    diff      show what changed in it            d      d
h    history   show the commits that made it      h      h
i    inspect   show what it is, and can do        i      i
o    open      by its kind; a program runs        o      o enter
p    put       words in the place of its lines    p                 p, |
e    edit      in ed, at its line                 e      e          i a c
t    create    a file, t notes.md, or a folder,   t
               t notes/
y    copy      to a folder, or a new name         y      y          y
x    move      to a folder, or a new name         x                 d
X    remove    to gone; a terminal closes         X      X          d X
f    find      files by name                      f /    /
s    search    files by what is in them           s                 /
```

As keys, a few take two steps or differ a little:

- y and x in fm hold the file, and p puts it in the folder you go to. x then p in the same folder renames it. y puts the address on the clipboard too, and in a view it does only that.
- X in the diff discards the change. In inspect p, x and X do what their rows say, and no other view has the three.
- s in the diff stages.

At a prompt, a verb with no name acts on this; given one, on that, and it becomes this, unless o opens it in a viewer of its own. Only o and e take your keys along: r, d, h and i show it, and you go on typing. f and s only list, and p, t, y, x and X act only on what you name, or say as this.

**They combine, for each takes an address and prints one.** $( ) puts one name in a sentence, and a pipe brings m, y, x and X a list, a line each:

```
s TODO plan.md | X    remove every line that s finds
ls *.log | x old      move them all into the folder old
X these               remove the rows you chose in fm

git add $(c)         this, for any command
cd $(c)              go to the folder you clicked
e $(f review.md)     edit the file that f finds, when it is the only one
e $(r marks:1)       edit what you marked last
X this               remove what you mean, with its line; X alone does nothing
c -                  go back to where you were, and again to return
h README.md          the commits that touched README.md
h README.md | cat    the same, printed
d .:HEAD             what the last commit changed; HEAD alone says it too
c -k README.md       say what kind of thing that is
```

r, d, h and i show you a thing at a prompt. **Into a pipe, a file or $( ) they print it instead**, and what you see stays as it is: r prints a text as it is, and the others a row a line, each starting with its address, as a hit of s does.

marks is a file, the newest mark first, and a name you can use anywhere, so the words you know do the rest. A file of your own called marks comes before it, in its folder.

```
m                 mark this
m README.md:21    mark that
r marks           list them; move to one, and ed is there
e marks           change the list by hand
X marks:2         take the second one out
X marks           clear them all
```

these is such a file too, each window's own: the rows you chose in fm, with space or by a drag over them. fm shows what a word or a script puts there, as it shows this.

```
X these            remove the rows you chose
x these doc        move them
f -e md | y doc    copy every markdown file into doc
s TODO | p these   what a search found is these
r these            see them all, a row each
```

**To go through many files, choose them and press ].** It takes this to the next of these, and [ to the one before, in ed, in fm and in every view, so what you look with stays and the file changes. At a prompt it is c ] and c [. A search's hits are walked the same way, line by line.

```
space      in fm, choose a row, or let it go; what is chosen stays as
           ] goes from folder to folder
e these    change the list by hand
esc        in fm, choose none: the list is empty, and no file is
           touched, where X these removes the files
```

At an end it says so and stays, and ed waits while something is unsaved. If you wander off, ] starts at the first again.

**To come back from a link, press -.** It takes this to the place a link, or a word you typed, took you from, line and all, and pressed again it takes you there once more. It works in ed, in fm and in every view, and what you read on the way is not counted. The window starts with no such place. At a prompt it is c -, and any verb takes - as it takes a name:

```
r -        what is at the place you were, as r ] is what comes next
e -        go back, and edit there
x a.md -   move a.md to the folder you were in
```

**What you remove, replace or discard is in gone, as it was**, till you do so again, by a word or a key. So no word asks first, for you can take it back; a key, which is easily hit, does:

```
r gone                        what went last
x gone/plan.md .              bring the file back
r gone/plan.md | p plan.md    put its text back as it was; again is redo
X gone                        empty it
```

It goes one step back, in this window. For a secret or a huge folder use rm, which keeps nothing. t, y and x write over no file: if a name is taken they say so, and stop. X and fm remove no file that ed holds unsaved. Lines of it p and X change in ed: it shows the new text, and u there takes it back. If one name of several is wrong, none is touched.

One script decides how a file opens, `sh/o`, by its kind. A few words do chores: lint checks Python and Markdown, a and b start an ai session, and w tidies the home folder.

Read `sh/w` before you use w: typed at a prompt, it does not ask. It deletes history, caches, gone and what e read of a terminal, replaces focus, guidelines, tagged and today in ~/Unsynced with fresh copies from ~/Data, and ends what still uses claude's scratch files.

## The frame

A slot is a place in the frame, and its tabs take turns in it. A name on a tab line is a button: a click shows that tab, a middle click closes it, + opens a terminal and × closes the one shown. In tmux only the first five are buttons. After a terminal's number stands the label you gave it, or with none, in the window, what runs there. A slot that f1 shows alone has ⛶ at the right end of its line, which brings the frame back. Closing a tab ends what runs in it, ed or a job, and does not ask.

```
Tab    in ed's normal mode or on a tab beside it: the tab shown before
esc    from the render, diff, history or inspect: back to fm
q      back to fm; in fm it asks, and y ends the frame
```

### The prefix

Press the backtick, then a key. Twice, it types a backtick. In tmux it is your own tmux.conf that makes it the prefix (`doc/usage.md:/## tmux/`).

```
key         in the window                in tmux
` t         hide or show the panel       the same, in a frame
` c         a new terminal               a new window
` "  ` %    a new terminal under,        a new pane under, beside
            beside
` x         close the terminal           close the pane, after a y
` ,         a label for the terminal     the same, or a name for the window
` !         this tab alone in its slot   the pane in its own window
` 1 to 9    the terminal of that name    that window
` tab       the terminal before          the window before
` o  ` ;    the next pane, the last one  the same
` arrow     the pane that way            the same
` k         clear the terminal           -
` [         all it has said, in ed       copy mode
` Enter     -                            make this pane the big one
` ?         these keys                   tmux's keys
f1          this slot alone, or back     this pane alone, or back
f11         full screen, or back         -
f12         as ` t                       as ` t, in a frame
```

### Back in what a terminal has said

The window keeps a terminal's last 8192 rows. You go back in them by hand or by keys, as in any terminal:

```
wheel              a few rows
right edge         a bar comes up under the pointer: press or drag it, and
                   the view goes there
a drag             held past the top or the foot, it goes on, and selects
                   more than a screen
shift-pgup pgdn    a page back, or on
shift-home end     the first row, or the prompt
` [                all of it in ed, where / finds, v selects and y copies
```

You see the same rows while more come in, until you type, which takes you to the prompt. ed shows it as it was when you pressed ` [; press that again for what came since.

In tmux, which keeps as many rows as your history-limit says, ` [ is its own copy mode. The other ways back enter that too, so what you type there is its keys until shift-end or q. A press beside the bar's mark is a page.

At a prompt no program gets these four keys; less and vim do. And once there are rows to go back to, a press on the last column is the bar's, and selects nothing.

### What runs is a noun too

% and a name says a tab of the frame, as its tab line shows it: %10 is the terminal whose tab says 10, %diff a view, %ed the one tab that ed runs in, %api the terminal you labelled api, %panel the terminal below, whichever it shows, and % alone the tab your keys go to. So %fm is the fm on your screen, where fm would be a file. The words you use on a file work on it, from any prompt and from a script:

```
o %10               go to it: in sight, only your keys move, or else it has
                    its slot alone
r %10               show it, and leave your keys where they are: beside you
                    in your own slot, alone in another
r %10 | less        all it has said, then its screen
e %10               the same as a text in ed, to search and copy
p %10 make          type make there; Return is yours
echo make | p %10   run it, for echo ends the line
r this | p %python3  run there what is selected in ed
p %fm out           what a tool can be asked, by its name; in the window only
t % make            start a terminal that runs make, or with no command a
                    shell; it says its name, %10, and waits out of sight
t % pause make      the same, and when make ends it waits for your Return,
                    for a terminal closes with its program
x %10 %11 %12       show just these of their slot, as its tab line has them
x %10               show just it
X %10               close it; those in sight beside it have its room
fr label %10 api    label it; with no word after it, take the label off
i %fm               what it takes, and what fm can be asked, by key and name
```

A program finds the name of its own terminal in $FR_TAB, or in tmux in $TMUX_PANE. b puts it in the name of the session it starts, scratch %10, so that one session finds another by its tab.

A view out of sight stands still until it is shown, so r %diff | cat prints what it showed last, and d | cat the diff as it is.

A terminal keeps its name from the moment it is made till it closes, wherever it stands. The tabs you show together stay so until you ask for one that is out of sight.

%next and %previous are the tabs after and before yours in its slot, and %- is the one shown there before. Only o moves you, but where x leaves out the tab you are in, and a sentence fits in another:

```
o %-               go back, as Tab does
o $(t %)           a new terminal, and you in it, as + does
r $(t % make)      make, beside you
```

Where a program runs, and no shell waits, p and X say which and ask first, and one key answers: y is yes, and any other no. But p asks nothing of one that t % started, for you talk to it. A script is refused, unless it says y itself: echo y | p %10 next.

```
fr tab                   list every tab: > has your keys, * is shown,
                         + is in sight beside it, - is out of sight,
                         < too, and is the one %- says,
                         _ is shown once the hidden panel is; talks says
                         that t % started what runs there, and # its label
fr panel hide            or show; bare, turn it
FR_WINDOW=none fr tab    ask the window, from outside it; so for any word
```

The layout is a text file, `cmd/fr/frame`. Edit it to change the frame.

## Reading: the same keys everywhere

fm, the render, the diff, the history and inspect all take these, beside the verbs:

```
j k          down, up; so do the arrows and the wheel
g G          the first row, the last
pgup pgdn    a page
/ n N        search, the next match, the one before
] [          the next of these, the one before
-            back to where you were
enter        open what the row names
?            the keys
q esc        back to fm; in fm q ends the frame, and esc chooses none
```

Where rows fold, in the render and the diff:

```
right left    show a part more, show it less; then go in, go out; l is right
L H           show everything, fold everything
{ }           the part before, the next one
```

left with nothing left to fold goes back to fm. Nothing you press here types text. Deleting and discarding ask first: y does it, and any other key is no.

## fm: move between files

One folder at a time. The row you are on is this, so a word at the prompt beside it means that file.

```
move
  l enter      into a folder; on a file, l reads it and enter opens or runs it
  left         up a folder, as backspace
  `            home
  z            a folder you visit often, by zoxide
  '            pin this row, or let the pin go
  tab          to the pinned row, or the one you came from
  .            show hidden files

find
  /            by name, in this folder
  f            by name, in every folder below
  s            by what is in them; e then opens at that line
  b            among your marks, and open it

make and change
  t            a new file, or a folder where the name ends in a /
  x p          rename: cut, and put where it stands
  X            remove, to gone; it asks, and y does it
  *            make it a program, or not
  shift-arrow  earlier or later, for a row whose name starts with a number

copy and move
  space        choose a row, and step down; y, x and X take all chosen
  drag         choose the rows it covers, and no other
  esc          choose none
  y x          copy, cut
  p            paste here
  @            link here
  u            forget what was copied
  Y            copy what the file holds
  = +          copy it to the same path under ~/Unsynced, and go there; +
               takes all that a folder holds

run
  o            open, or run a program in a terminal
  V            gitk
  F            format, for Python and Markdown
  ;            a terminal in this folder
  a w          an ai session here; the wipe (the verbs, above), after a y
  q            quit
```

- p writes over nothing. While a name is taken it asks for another, and offers that one to edit, so x p renames. Esc leaves the file out, and a cut one is still held: X what is in its way, then p again.
- The bottom line shows what is pending: [2] chosen, cp:2 copied, cut:2 cut, and pin: the pin. A row that is cut says cut. Going to another folder by hand forgets what is chosen, and not what is copied.
- A name that starts with a number, 01-a, is in an order: numbered rows come first, then folders, then files.

fm runs alone too. fm goes where this goes, and fm doc opens doc and stays.

## The other tabs: read a file four ways

The words r, d, h and i open these. Outside a frame each opens below; given no name it goes where this goes, and given one it stays.

### Render

What the file says, as parts that fold: a note's headings and lists, a program's functions, everything in a folder. Moving to a part moves ed to its line. A Mermaid flowchart in a note is drawn; any other chart is shown as it is written.

### Diff: what git has changed

The whole repository: untracked, unstaged, unmerged, staged and unpushed. With nothing changed, the last three commits, for A to amend and enter to show. What a key would take is lit.

```
s u    stage, unstage: the hunk, the file or the section you are on
u      on the newest commit, if not pushed: undo it, its changes staged again
X      discard it: an untracked file is deleted; unstage a staged one first
E      edit the hunk in your $EDITOR, and stage what is left of it
C A    commit what is staged; add it to the last commit
P      push; if the branches went apart, it asks whether to force it
R      read git again, if it missed a change
```

C, A and P run in a terminal of the panel, so git can ask you there. To mend a conflict, edit the file with e, then press s on it. Pull, branch and stash in a terminal.

### History: the commits

A row each, drawn as a graph, the newest 300. enter shows one. On a file, only the commits that touched it. A, C, P and R work as in the diff.

### Inspect: what can be done to it

What the thing is, and a row for each verb it takes, with its letter. enter runs the row you are on, and p, x and X run theirs from any row; a * asks first. enter on the last row asks, in the panel, for a command of your own, and runs it on the thing.

### As text

Into a pipe, d, h and i print their tab, and r a folder, a row a line, each starting with its address, so a verb takes what grep leaves. r prints a file's own text, so its parts are ol's to print:

```
d | grep +fixme | X                      take out the lines you added
r old | grep .log | X                    remove the logs that old holds
c $(ol -p render main.go | grep load)    go to a function
r $(ol -p render main.go | grep load)    its text, whole
d $(h README.md | sed 1q)                what its last commit changed
```

## ed: write

ed has two modes, and its bottom line names the one you are in: click it to switch. In insert it is a plain editor. In normal, letters are commands: select first, then act on what is selected.

```
insert, and normal too
  arrows        move; with shift, select; with ctrl, by word
  home end      the line's ends; with ctrl, the text's
  pgup pgdn     a page
  ctrl-c x v    copy, cut, paste
  ctrl-z y      undo, redo
  ctrl-a s      select all, save
  delete        what is after the cursor, or the selection
  drag          select
  two clicks    the word; on a bracket or a quote, what its pair holds
  three clicks  the line
insert alone
  esc           to normal
  backspace     with ctrl, a word back; ctrl-delete, a word on
```

If those are all you want, press i and stay there. The rest is normal's.

```
move
  h j k l       a step
  w b e         a word on, a word back, to its end
  0 $           the line's start, its end
  { }           the blank line before, the next
  g G           the first line, the last
  :             to a line, by its number
  '             back to where you were in the text, or what you had selected

select
  x             the line; again, one more; the foot counts them
  %             everything
  m             to the matching bracket, or quote
  f t           to a letter on this line, or up to it; F T, backwards
  ; ,           the last of those again, on or back
  v             extend: every move now grows it, till an edit; o moves its
                other end
  space esc     let it go

change
  i a           insert before, after
  A             insert at the line's end
  o O           a new line below, above
  d c           delete; change, which leaves the space around it and inserts
  D C           the same, to the line's end
  X             delete whole lines
  y Y           copy; copy to the line's end
  p P           paste after, before; over a selection, in its place,
                with the space around it left
  r ~           replace each letter by one; switch its case
  > <           indent, and back, by the file's own step
  =             fill the paragraph to its width; in Markdown, to one line
  |             through a command of the shell; what it prints takes its place
  J             join the lines selected, or this one and the next, with a space
  u U           undo, redo
  .             the last change again: w d . . takes three words
  Q             start a change of many keys, and Q again ends it; . says it
                all, and 9. nine times, or till a key of it finds nothing

find
  / n N         search, the next, the one before
  *             search for what is selected, a word only whole
  ] [           the next of these, the one before: the files chosen in fm,
                or the hits of a search
  -             back to where you were before a link, in this file or another

file
  s             save
  enter         send the line, or what is selected, to the terminal below
  R             read the file again
  q             quit, or in the frame back to fm; unsaved work is asked for
```

To have an AI rewrite a paragraph, select it, press | and type claude -p 'improve this'. Its answer takes the paragraph's place, selected, and u has the old one back. From a terminal, r this | claude -p 'improve this' | p this does the same to the file.

- A number repeats a key: 3w is w w w, the third word. An insert begins but once.
- Moving selects what it crosses, so w d deletes a word, and x y p doubles a line. Moving again starts afresh.
- After x, j and k carry the whole line along: x j is the next line, and x v j the two.
- To change a word everywhere: /old, Return, c new, esc, then . for each, or n to pass one by.
- If the file changed on disk, s says so and writes nothing. R reads the new text, u brings yours back, and s then writes it.
- ed follows this only while nothing is unsaved.
- What you select in the frame's ed is this, so any word at a prompt acts on it.

### Run a file as you write it

Start python, or any program that reads lines, and show it. Then enter in ed runs the line you are on there, and goes to the next:

```
o $(t % python3)    start it, and go to it; then click back into ed

in ed         in the terminal
a = [3, 4]    >>> a = [3, 4]
sum(a)        >>> sum(a)
              7
```

- A line goes with what is indented under it, so enter on def sends the whole function. Select to send less, or more; unsaved text goes too.
- A middle click in a selection sends it as well.
- At a shell, enter only types the line and takes you there: Return is yours.
- What was sent is this. So from a prompt or a script the same is r this | p %panel, and r %panel | cat prints what came of it.
- A program that you did not start with t % gets nothing, for it would take the text as its keys.

ed alone: ed note.md, ed with no name to follow this.

## tmux: outside a frame

sys's half of tmux is `tmux/conf`, and yours is your own tmux.conf. The buttons and the keys above need these lines in it:

```
set -g mouse on
set -g mode-keys vi
set -g prefix `
bind-key ` send-prefix
bind-key Tab last-window
bind-key -n F1 resize-pane -Z
source-file ~/src/sys/tmux/conf
```

Then every pane has the three buttons, and this:

- The first pane is the big one, and the rest stack beside it. ` Enter makes the pane you are in the big one.
- In copy mode, o opens the word, and p puts the word or the selection at the prompt. In a selection o goes to its other end, as in ed.
- The middle button goes to the marked pane (tmux select-pane -m), else to the last shell you were in.
- The pointer goes with your keys, so the next click is there already.

## Change it

There are no config files. Keys are tables in the code, and ? is made from the same tables. Edit one, then run ./build and start the program again. The frame is read as fr starts, and tmux's half by tmux source-file, with no build.

```
fm's keys          cmd/fm/4-actions/01-table/02-bindings.go
ed's keys          cmd/ed/3-mode/03-normalkeys.go, 09-plainkeys.go
reading keys       lib/view/7-keys/05-reads.go, 06-folds.go
git's steps        cmd/ol/5-git/1-repo/09-steps.go
the diff's         cmd/ol/5-git/2-diff/14-diffkeys.go
the history's      cmd/ol/5-git/3-history/04-historykeys.go
what opens what    sh/o
a kind's verbs     sh/c
the frame          cmd/fr/frame
the window's keys  cmd/window/7-window/12-input/09-framekeys.go
tmux's half        tmux/conf
```

A new command is a script in sh/. Its first line says whose tools it works by: `9 rc` is Plan 9's sed, awk and grep, and `u sh` the system's. So it is right whoever starts it. Your own program it starts by spawn or pause, which say u, or the program would get the script's tools. build, install and needs say neither, for they run before plan9port is there.
