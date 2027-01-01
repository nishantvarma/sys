# usage: how to work in sys

Read the first four parts once, in order. The rest is for looking up: a part for each program, its keys in tables. In any program, ? lists its keys too.

What is here works today. Why each thing is as it is, is in `doc/design`, or beside the code, in the README.md of `lib/desk`, `cmd/wm`, `cmd/ed` and `cmd/ol`.

## Start

Type fr in a project's folder. In tmux a desk opens in a new window of that; anywhere else it opens in a window of its own.

```
fr                  a desk, here
fr FILE             in tmux, the desk that FILE is the text of
fr -w [thing]       in the window, opened at thing; one that runs is reused
fr -w -l [thing]    the same in light colours, if no window runs yet
```

```
┌────────────┐ ┌─────────────────────────────────────────────┐
│ fm         │ │ view  edit  read  diff  hist  info          │
│ your files │ │ the file fm is on, seen one way a name      │
│            │ └─────────────────────────────────────────────┘
│            │ ┌────────────────────────────────┐
│            │ │ shell  1  +                    │
│            │ │ a terminal                     │
└────────────┘ └────────────────────────────────┘
```

Each box is a group, and its first line, the tag, has the names of its tabs, which are what it can show. You start in fm. j and k move over the files, and the view shows the one you are on. These five moves are enough to begin with:

```
right    on a file: read it, and run nothing
e        edit it, in ed
esc      back to fm; from ed, esc and then q
Tab      on the view: the name shown before, and back again
f12      put the terminals away, or back
```

q in fm, then y, ends the desk. The window opens again with its groups as you left them.

Save with ctrl-s in ed. Closing the window, or ed's own name, does not ask, and q in fm does: where it says discard unsaved, and which files, y ends the desk. Either way what was unsaved is then in gone, by the file's name, and you can take it back (`doc/usage.md:/What you remove, replace or discard/`).

## This: the thing you mean

Every tool shares one current thing, called this: a file, a folder, a line, a commit or a url. You point at something, and every tool goes there. Moving in fm points, a click points, and so does a word you type. Each tmux window has a this of its own, and sys's window has one.

It is written as an address, plain text that says where and then what:

```
README.md         a file
doc/design        a folder
README.md:21      a line; README.md:21,30 is ten of them, and
                  README.md:/Start/,/shell/ from the first line that says
                  the one to the next that says the other
HEAD              a commit; kept as its hash, with its repository
https://go.dev    a url
```

So the output of grep, git or a compiler is full of things to click.

## The mouse: three buttons

A button means the same in every tab.

```
left      select it: every tool goes there, and nothing runs
right     open it, by its kind
middle    put it in the terminal your keys were in last, or else the first: a
          shell waits for your Return, and a program you talk to runs it
```

Say you search in a terminal:

```
$ grep -rn 'one thing in every tab' doc/design
doc/design/mouse.md:3:**A button means one thing in every tab**: ...
```

- Left click the address. ed shows line 3, fm stands on the file, and your keys stay in the terminal.
- Right click it, and your keys go to ed too, on line 3. A url opens in the browser, a commit in git show, a PDF in its viewer, a Markdown file, named with no line, in read, where e is its source, and %1 is the terminal of that name.
- Type wc -l, middle click it, and press Return: its lines are counted.
- Middle click a folder at an empty prompt, and press Return: the shell goes there, if it is a bash with shopt -s autocd.

A right click is o everywhere: a script opens in ed, as any text does, and an archive is unpacked, in a new terminal. To run a program, press ! on its row, in fm, in info or in marks; or middle click its name, which puts it at the prompt, and press Return.

In a terminal of the window, the word you left click has a line under it once it is this, until your next key or click. Where a program there takes the mouse for itself, hold shift.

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

A verb has one letter, and it is the same at a prompt and as a key in fm, read, the diff, hist and info. At a prompt you type it with a name, r README.md; as a key it acts on the row you are on. ed is for typing, so it has keys of its own. The view's tabs are verbs too, edit, read, diff, hist and info: the tab and the verb are one word.

```
     verb      what it does                       fm     the views  ed
c    select    make it this; alone, print this    c      c          any move
m    mark      keep it in marks, for later        m      m
r    read      show what is in it                 r      r
d    diff      show what changed in it            d      d
h    hist      show the commits that made it      h      h
i    info      show what it is, and can do        i      i
o    open      by its kind; a script, in ed       o      o enter
p    put       words in the place of its lines    p                 p, |
e    edit      in ed, at its line                 e      e          i a c
t    create    a file, t notes.md, or a folder,   t
               t notes/
y    copy      to a folder, or a new name         y      y          y
x    move      to a folder, or a new name         x                 d
X    remove    to gone; a terminal closes         X      in diff,   d X
                                                         info
f    find      files by name                      f /    /
s    search    files by what is in them           s                 /
```

As keys, a few take two steps or differ a little:

- y and x in fm hold the file, and p puts it in the folder you go to. x then p in the same folder renames it. y puts the address on the clipboard too, and in a view it does only that.
- X in the diff discards the change. In info p is its name, put at the prompt, and y its address, on the clipboard; x and X do what their rows say. No other view has p, x and X but the diff, its X.
- s in the diff stages.

At a prompt, a verb with no name acts on this; given one, on that, and it becomes this, unless o opens it in a viewer of its own. Only o and e take your keys along: r, d, h and i show it, and you go on typing. f and s only list, and look in any folder or text that you name, desk and gone too: s ed desk. p, t, y, x and X act only on what you name, or say as this.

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

r, d, h and i show you a thing at a prompt. **Into a pipe, a file or $( ) they print it instead**, and what you see stays as it is: r prints a text as it is, and the others a row a line, each starting with its address, as a hit of s does. d of a file or a folder prints what changed in that alone, and d with no name all that changed.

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

**What you remove, replace or discard is in gone, as it was**, till you do so again, by a word or a key. Only a change of the desk empties nothing: its old text takes the place of the one in gone, and the rest stays. So no word asks first, for you can take it back; a key, which is easily hit, does:

```
r gone                        what went last
x gone/plan.md .              bring the file back
r gone/plan.md | p plan.md    put its text back as it was; again is redo
X gone                        empty it
```

It goes one step back, in this window. For a secret or a huge folder use rm, which keeps nothing. t, y and x write over nothing: if the name of a file, or of what runs, is taken they say so, and stop. X and fm remove no file that ed holds unsaved. Lines of it p and X change in ed: it shows the new text, and u there takes it back. If one name of several is wrong, none is touched.

One script decides how a file opens, `sh/o`, by its kind. A few words do chores: lint checks Python and Markdown, a and b start an ai session, and w tidies the home folder.

Read `sh/w` before you use w: typed at a prompt, it does not ask. It deletes history, caches, gone and what e read of a terminal, replaces focus, guidelines, tagged and today in ~/Unsynced with fresh copies from ~/Data, and ends what still uses claude's scratch files.

## The desk

**What you see is drawn from a text: a line a group, which says what it shows, and under it a line a tab.** What your hand does is written there, and what you write there is seen. This is what a desk begins as:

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
tab      one thing that runs, or shows
group    a name with tabs under it: a frame on the screen, with one tag
desk     the outermost group
```

desk is a name you can use anywhere, as marks is, so the words you know do the rest:

```
e desk                        change it by hand; the groups follow a save
r desk | lay work | p desk    lay every group by the shape work
s TODO | lay grid | p desk    a group for each hit, in a grid
r gone/desk | p desk          the text before that, back
r desk > mine                 keep it in a file
```

p and X put no text there that cannot be laid: they say what is wrong, by its line, desk:1, and the desk stays as it is. ed saves what you have, for you are at work on it.

What has no line in the new text is closed, even the terminal that you typed it in. In the window ` c opens another, so that you can take the old text back. The window keeps its desk when it closes. One of tmux's goes with its tmux window, and fr mine opens one like it.

### The text

A line has these in this order, with two blanks or more between them, or one after a - or a +, and only the name must be there:

```
fm           the name. With no more it is what runs, or an address, plan.md
- or +       away: it does not show, and its name waits, a tab's on the tag
             and a group's in the bottom row; or in the whole room of its
             group
3,1 36x37    where your hand put a group: its column and row, and its size,
             in letters and rows
= read       a shape: which of its names show, and how they stand
$SHELL       the rest: what runs, or an address, plan.md:3
```

A line with two blanks before it is a tab of the group above it. A tab with names under it is a group in that group, with a tag of its own, and so on, as deep as you like. The line that is a shape alone is the desk's own, and one that starts with # is a note to yourself.

A shape says who stands where, and takes the names of a list in turn:

```
a | b     side by side
a / b     one above the other
( )       a part that is parted again: _:25 | (_ / _:12)
_         in the place of a name: the next one that the shape does not name.
          The last _ has all the rest, and shows the first that is not away
a:25      25 letters wide, or rows high
a*2       two shares of what is left, where the others have one
a>60      a share, and 60 at the least
_>80+     as many places as there are names for and as fit, each 80 at the
          least: side by side, or after a / one above another
grid      a shape by its name: side, work and grid are there on every desk
```

The first line above names work, `_ | (_*2 / (_>80+))*4`: fm at the left, and beside it, four times as wide, the view over the terminals, twice as high as they are. So a larger window has more of each.

**What you put away leaves its room to the others, and as it comes back they give it up.** A group that you drag by its tag is loose: it has a place on its line, and lies there on top, and the others close up under it as you let it go. Where the corner of another stands already it lies three letters and a row on, so that both are seen. Press its tag with the right button, and it is among them again, where it was.

A shape does the same in a group. One of terminals has _>80+ if you give it no other, so in a wide one you see several, with one tag over all:

```
┌─────────────────────────────────────────────────────────────────────┐
│ shell  1  2  3  +                                           –  ⛶  × │
│ $ go test ./...                  │ $ git log                        │
│ ok                               │ commit 0d63686                   │
└─────────────────────────────────────────────────────────────────────┘
```

1 and 2 show, so they are bold, and 3 has no room. In a wider group it shows too. Click it, and it shows now: of the two the one that you used longest ago is put away for it, with a - on its line.

What is wrong with a text is said on the bottom row, with its line, and p says it too. The groups stay as they were till you mend it.

### With the mouse

On a tag, on a line and on the ground the buttons are for the desk, and the middle one does nothing:

```
a name on a tag      click it, and that tab shows; the group's own name, and
                     it shows what it is itself. Drag it, a tab or the group
                     itself, to the tag of another group, and it is a tab
                     there; or anywhere else, and it is a loose group, a tab
                     half as large as it showed
a tag                drag it by a blank, and the group moves, and goes in no
                     other; click a loose one twice, on its name or on
                     none, and it is as large as what it shows.
                     A right click has the group loose where it stands, or
                     puts it back
–  ⛶  ×              put the group away; give it the whole room, or take it
                     back; close the terminal there that you used last, or
                     where none shows the group
+                    on a group of terminals: a new one there
between two          groups, or tabs, that a shape lays: drag there, or the
                     line of either, and both are sized
the line around a    drag it, or its corner: the size of a group that lies
group                loose
the ground           drag a new group over it: of this, or by the right button
                     a terminal
```

Closing a group or a tab ends what runs there, ed or a job, and does not ask. What was put away for it, or gave way to it, is back as it goes, and where all the tabs of a group are away the first shows.

### The bottom row

**The last row is the desk's own tag.** It has the desk's groups, in the order of the text, as a group's tag has its tabs, and those that show are bold. Where you are, a name is white on grey: in this row the group where your keys go, and on a group's tag its tab. Every other name is soft, a tab that shows is bold on grey, and a name is red or green where a command ended (`doc/usage.md:/What a name says/`). At its right end are four names that every desk has, each there while it is not open, for an open one stands at the left:

```
 fm  view  shell                                          term      keys  desk
```

```
a group      click it, and it shows, and your keys go there
term         a new terminal, where the others are; it is always there
fm           the files, where you closed fm
keys         the window's keys, as ` ? shows them
desk         the desk's text in ed, in a group of its own
```

### What a name says

**A command that ends while your keys are elsewhere colours the name of its tab**, the line around the group and the group's name in the bottom row: green where it ended well, red where not. It is so until you go there, or the next command begins there. The line around the group with your keys stays blue; that around the group before, where ` tab goes, is grey while nothing there says more. The view's ed has a dot after its name while it holds text you have not saved; an ed in a terminal says so on its own last line. fr names says both in words, %1: bash shell shown ended 1 and %edit: ed view before unsaved.

The shell is what says how a command ended, and bash does with two lines in your ~/.bashrc, after any other that sets PROMPT_COMMAND. A shell that says nothing shows nothing:

```
PS0='\e]133;C\a'
PROMPT_COMMAND='printf "\e]133;D;$?\a";'$PROMPT_COMMAND
```

### The prefix

Press the backtick, then a key. In tmux it is your own tmux.conf that makes it the prefix (`doc/usage.md:/## tmux/`), and there the keys are tmux's own but for two, t and Enter.

```
key         in the window                  in tmux
` c         a new terminal, a tab where    a new window
            the others are
` e         all the terminal said, in ed   -
` g         a new group, by the line that  -
            you write
` k         clear the terminal             -
` n         the next drag, wherever it     the next window
            begins, is over the ground
` o         the next tab that shows        the next pane
` t         put the terminals away, or     the same, on a desk
            back
` x         close the terminal, or else    close the pane, after a y
            the group
` !         this tab alone in its group,   the pane in its own window
            where the shape has no +
` "  ` %    a new terminal in this group,  a new pane, under or beside
            under or beside
` ,         the line of this tab, or of    a name for the window
            a group with none, to change
` 1 to 9    the terminal of that name, in  that window
            this group before others
` ?         these keys, as a group         tmux's keys
` ]  ` [    the next tab in this group,    paste, and copy mode
            the one before, round
` `         a backtick                     the same
` arrow     the tab that way               the pane that way
` space     all groups that are loose go   the next layout
            back, or all come loose
` tab       the group before               the window before
` Enter     -                              make this pane the big one
f1          this group in the whole room,  the same, for the pane
            or back
f11         full screen, or back           -
f12         as ` t                         as ` t, on a desk
```

` ! writes the tab as the shape of its group, = 4, and the group's line, in e desk, has that to take off. A shape with a +, as terminals have by themselves, stays, and so do the others beside, so there the key does nothing.

` , and ` g ask for a line in the bottom row, as the text has it: a name, a place, a shape, what runs. Return writes it, esc leaves it, and one that is wrong stays there to mend, after what is wrong. ` g begins with the name of the folder you are in, and the group has a terminal.

In ed's normal mode, and on a view beside it, Tab is the tab its group showed before. Esc and q go back to fm: esc from a view, and q from ed too. In fm q asks, and y ends the desk.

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
` e                all of it in ed, where / finds, v selects and y copies
```

You see the same rows while more come in, until you type, which takes you to the prompt. ed shows it as it was when you pressed ` e; press that again for what came since.

In tmux, which keeps as many rows as your history-limit says, ` [ is its own copy mode. The other ways back enter that too, so what you type there is its keys until shift-end or q. A press beside the bar's mark is a page.

At a prompt no program gets these four keys; less and vim do. And once there are rows to go back to, a press on the last column is the bar's, and selects nothing.

### What runs is a noun too

% and a name says what runs under that name on a tag: %1 is the terminal 1, %diff a view, or %view/diff where more groups have one, %view what that group shows, %ed the one name that runs ed, and % alone the one your keys go to. A tab of a group in a group has its whole path, %web/db/log. So %fm is the fm on your screen, where fm would be a file. The words you use on a file work on it, from any prompt and from a script:

```
o %1                go to it: its group shows it, and your keys go there
r %1                show it, and leave your keys where they are; beside you,
                    where it is in your own group
r %1 | less         all it has said, then its screen
e %1                the same as a text in ed, to search and copy
p %1 make           type make there; Return is yours
echo make | p %1    run it, for echo ends the line
r this | p %python3 run there what is selected in ed
p %fm out           what a tool can be asked, by its name; in the window only
t % make            a new tab where the terminals are, that runs make, or
                    with no command one more of them; it says its name, %2,
                    and waits out of sight
t %build make       the same, and the tab is called build: %build
t %sys/             a group, as t notes/ is a folder, with a terminal in it
x %1 %tests         call it tests, where no group is called so
x %2 %sys           move it to the group sys, and go with it; x %1 %2 %sys
                    moves both
x %2 desk           out of its group, to be one of its own on the desk
X %1                close it; X %shell closes the group, with all its tabs
i %fm               what it takes, and what fm can be asked, by key and name
```

What you start is a tab where a terminal is: in your group, or the one you used last, or else in a new group, shell. It runs in the folder that the desk was opened on, or in tmux in that of the pane you say it in. A name keeps what it runs from the moment it is first shown till it is closed, wherever its group stands. One that ended stays with what it said last, but a terminal goes with its shell. One out of sight stands still until it is shown, so r %diff | cat prints what it showed last, and d | cat the diff as it is.

%] and %[ are the names after and before yours in its group, and %- is the one shown there before. Only o moves you, and x, as you go with what it moves; and a sentence fits in another:

```
o %-               go back, as Tab does
o $(t %)           a new terminal, and you in it, as + does
r $(t % make)      make, in sight, and you stay
```

Where a program runs, and no shell waits, p and X say which and ask first, and one key answers: y is yes, and any other no. X asks once for a whole group, and of a line of the desk too, X desk:7. The desk as it was is then in gone, so r gone/desk | p desk has the group back, and its programs start anew. p desk does not ask. But p asks nothing of one that t % started, for you talk to it. A script is refused, unless it says y itself: echo y | p %1 next.

A program finds its own name in $card, %2 say. b puts it in the name of the session it starts, scratch %2, so that one session finds another.

A program with a window of its own can fill its tab with that. $WINDOWID says where, and each program has a flag of its own to be told so, --wid=, -w or -e say. The tab is a terminal still, with the window over it, so the words mean there what they mean of any terminal; and once the window goes, the terminal shows again.

```
video  mpv --wid=$WINDOWID talk.mkv     a line of the desk
mpv --wid=$WINDOWID talk.mkv            the same, at a prompt in the tab
t %clip 'mpv --wid=$WINDOWID talk.mkv'  in a new tab; quoted, so $WINDOWID is
                                        that tab's and not yours
o %video                                go to it, and mpv has your keys
x %video %shell                         move it to the group shell, and the
                                        film plays on
echo y | X %video                       close it, and mpv with it
fr names                                %video: mpv video keys
r %video | cat                          what mpv said, for a film has no text
echo -n " " | p %video                  a space typed there: the film stands
```

Your keys go to that program while its tab has the eye, however that went there: by o %video, by a click on its name or in it, or as the pointer crosses into it. Only the backtick is the window's there, with the key after it: ` o leads out, ` ` types one for the program, and f1, f11 and f12, which are the program's alone, come after it too, as ` f1. Once the program has gone, they are the terminal's again.

### Every window of a screen: wm -m

wm -m is the window manager of the screen that $DISPLAY names. The desk has all of that screen, and every window is a tab of it. Where another window manager runs it says so, and changes nothing. Try it in a screen of its own, by Xephyr, with a home of its own, for a desk is one window's:

```
Xephyr :7 -screen 1600x900 &
mkdir -p /tmp/try
HOME=/tmp/try DISPLAY=:7 wm -m
```

A line of the desk starts a program as any other does. The tab is its terminal till the window comes, and that lies over it then, so what the program says is still there to read. A window that no line started gets a line, the last, by its class and X's number for it, and the line goes as the window does:

```
web  firefox           a line that you write, and %web is the window
zathura  0x2c00007     one that wm writes: zathura plan.pdf &, at a prompt

o %web                 your keys go to it
i %web                 its title, class, number and process, and what it can do
fr what %web           those rows alone, for a script
x %web %shell          move it to the group shell, and it runs on
r %web | cat           what firefox said on its terminal; %zathura has none,
                       and r, e and p say so
X %web                 ask it to close
```

A menu, dmenu and a lock lie over the desk, and wm has no say in them. This differs from a window of sys among others:

```
a new window     leaves your keys where they are, but one of the program that
                 has them takes them along
the backtick     is the prefix in every window, and ` ` types one
X, × and ` x     ask the windows there to close, and the line goes as they do.
                 What one holds unsaved it asks you. Of one that is there two
                 seconds later X says the command that ends it, with status
                 1, and × and ` x say it in the bottom row. Where one cannot
                 be asked that is said at once, and none there is
a line taken     is there again while its window is, for to take it out asks
out of the text  and ends nothing
q and y in fm    ask every window to close, and the desk ends once all have,
                 and their programs; one that stays is said in the bottom
                 row, and keeps the desk. Fm killed ends nothing
a text with a    still gives you a desk: what it was, or at the start the one
fault in it      that every desk begins as, with a terminal to mend it from.
                 The bottom row says what is wrong, and what you change on
                 the desk goes as the text is mended. So it is on a full
                 disk, but there it is written once there is room
a dialog         lies over the middle of its window's tab, and has the keys
                 there; a press beside it gives them to the window
a splash         lies there too, or in the middle of the screen, with no keys
full screen      is for a tab: by the program's own key, f in mpv, or by ` f11.
                 So again it is as it was, or as your keys go elsewhere
what asks for    rings: a bell, a window that wants a look, or one that came
you              where there was no room. Its name has a colour till you go
                 there, and fr names says rings
o                takes you to the window that it opens, or to the browser that
                 has the page
a second screen  stays bare
```

### The words of fr

What the verbs say of a file they say of what runs. These are for what only a screen has, each there and back:

```
fr away [NAME]        put a group away, or back: –; or a tab, by its name.
                      fr away '$SHELL*' takes all groups that run such a text
fr full [NAME]        give a group the whole room, or take it back: ⛶; or a
                      tab all of its group, by its name
fr loose [NAME]       take a group out of the shape, to lie where it stands, or
                      put it back; a tab, by its name, is a loose group then.
                      fr loose '*' puts all back, or where none is loose
                      takes out all that show. It says the name that this
                      has now
fr names              what runs, a line each, %1: bash shell keys: its name,
                      the program, its group, how you see it, and what is
                      said of it
fr show NAME          r; fr show 'a / b' is a shape of the group's names, and
                      fr show - is Tab
fr what NAME          what the window of a tab says of itself, under wm -m
```

How you see it is keys, for the one with your keys, shown, for one that is, or before, for what its group showed before that, or as it was put away; and for the rest it is left out. After it stands ended 1, rings or unsaved, where that is so (`doc/usage.md:/What a name says/`), but not in tmux. So cut -d' ' -f2 is always the program.

With no name each means the group it is said in. From outside the window that is none, so away, full and loose ask which name, and - is then of the group with your keys. A name is looked for there first, then in the groups around it, and then in the rest of the desk. From outside a word reaches the window by name: FR_WINDOW=none fr names.

fr has more words, which the verbs, the tags and the keys say underneath, and a script need not: fr nosuch lists them all.

### In tmux

tmux shows the same desks, and of these things it has less:

```
the bottom row        tmux's own bar is there. fr names lists what does not
                      show, and o %NAME brings any of it
how a command ended   is not said, nor what is unsaved
several tabs          a group shows one of them, the one you used last, and
                      its tag has the others
a place by hand       the shape lays every group. The line keeps its place,
                      for the window
⛶ and fr full         are tmux's own zoom, as your f1
a click on a name     works for the first five of a tag, and o %NAME for all
an edge you drag      stays till something else shows. Write its size in the
                      shape to keep it
a program's window    fills no tab. $WINDOWID is the terminal that tmux is in,
                      and a film there would fill all of that
a text you save       is read by the next word of fr, fr names say
the last group        stays in sight, for a window of tmux has a pane
the middle button     goes to the pane you marked, or else the first terminal
```

A pane that you split off a desk is yours, and tmux lays the window out while it is there.

## Reading: the same keys everywhere

fm, read, the diff, hist and info all take these, beside the verbs:

```
j k          down, up; so do the arrows and the wheel
g G          the first row, the last
pgup pgdn    a page
/ n N        search, the next match, the one before
] [          the next of these, the one before
-            back to where you were
enter        open what the row names
!            run it, if it is a program, in a new terminal; Return ends that
?            the keys
q esc        back to fm; in fm q ends the desk, and esc chooses none
```

Where rows fold, in read and the diff:

```
right         show a part more, then go in; at the end, open the row: a line
              in ed, a commit in the diff, a link where it leads; l is right
left          shut the part you are on, or go to the one it is in
L H           show everything, fold everything
{ }           the part before, the next one
```

left on the outermost part, shut, goes back to fm. Nothing you press here types text. Deleting and discarding ask first: y does it, and any other key is no.

## fm: move between files

One folder at a time. The row you are on is this, so a word at the prompt beside it means that file.

```
move
  l enter      into a folder; on a file, l reads it and enter opens it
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
  b            your marks, as r marks shows them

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
  o            open, as a right click does
  !            run it, if it is a program: a * is after its name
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

## The views: read a file four ways

The words r, d, h and i show these, each a tab of the group view. Without a desk each opens in a terminal of its own; given no name it goes where this goes, and given one it stays.

### Read

What the file says, as parts that fold: a note's headings and lists, a program's functions, everything in a folder. Moving to a part moves ed to its line. A Mermaid flowchart in a note is drawn; any other chart is shown as it is written.

### Diff: what git has changed

The whole repository: untracked, unstaged, unmerged, staged and unpushed. With nothing changed, the last three commits, for A to amend and enter to show. What a key would take is lit.

```
s u    stage, unstage: the hunk, the file or the section you are on
u      on the newest commit, if not pushed: undo it, its changes staged again
X      discard it, into gone; unstage a staged one first
E      edit the hunk in your $EDITOR, and stage what is left of it
C A    commit what is staged; add it to the last commit
P      push; if the branches went apart, it asks whether to force it
R      read git again, if it missed a change
```

C, A and P run in a new terminal, so git can ask you there. To mend a conflict, edit the file with e, then press s on it. Pull, branch and stash in a terminal.

### Hist: the commits

A row each, drawn as a graph, the newest 300. enter shows one. On a file, only the commits that touched it. A, C, P and R work as in the diff.

### Info: what can be done to it

What the thing is, and a row for each verb it takes, with its letter; p and y are there as what they give, its name and its address. enter or right runs the row you are on, and p, x and X run theirs from any row; a * asks first. enter on the last row asks, in a new terminal, for a command of your own, and runs it on the thing.

### As text

Into a pipe, d, h and i print what they show, and r a folder, a row a line, each starting with its address, so a verb takes what grep leaves. r prints a file's own text, so its parts are ol's to print:

```
d | grep +fixme | X                    take out the lines you added
r old | grep .log | X                  remove the logs that old holds
c $(ol -p read main.go | grep load)    go to a function
r $(ol -p read main.go | grep load)    its text, whole
d $(h README.md | sed 1q)              what its last commit changed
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
  enter         send the line, or what is selected, to the terminal
  R             read the file again
  q             quit, or on a desk back to fm; unsaved work is asked for
```

To have an AI rewrite a paragraph, select it, press | and type claude -p 'improve this'. Its answer takes the paragraph's place, selected, and u has the old one back. From a terminal, r this | claude -p 'improve this' | p this does the same to the file.

- A number repeats a key: 3w is w w w, the third word. An insert begins but once.
- Moving selects what it crosses, so w d deletes a word, and x y p doubles a line. Moving again starts afresh.
- After x, j and k carry the whole line along: x j is the next line, and x v j the two.
- To change a word everywhere: /old, Return, c new, esc, then . for each, or n to pass one by.
- If the file changed on disk, s says so and writes nothing. R reads the new text, u brings yours back, and s then writes it.
- ed follows this only while nothing is unsaved.
- What you select in a desk's ed is this, so any word at a prompt acts on it.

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
- What was sent is this. So from a prompt or a script the same is r this | p %python3, and r %python3 | cat prints what came of it.
- A program that you did not start with t % gets nothing, for it would take the text as its keys.

ed alone: ed note.md, ed with no name to follow this.

## tmux: without a desk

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

There are no config files. Keys are tables in the code, and ? is made from the same tables. Edit one, then run ./build and start the program again. The two texts of the desk are read as a desk is, and tmux's half by tmux source-file, with no build.

```
fm's keys          cmd/fm/4-actions/01-table/02-bindings.go
ed's keys          cmd/ed/3-mode/03-normalkeys.go, 09-plainkeys.go
reading keys       lib/view/6-keys/05-reads.go, 06-folds.go
git's steps        cmd/ol/5-git/1-repo/09-steps.go
the diff's         cmd/ol/5-git/2-diff/14-diffkeys.go
hist's             cmd/ol/5-git/3-hist/04-histkeys.go
what opens what    sh/o
a kind's verbs     sh/c
a new desk         cmd/fr/desk
a tag's signs      cmd/fr/names, and the bottom row's, and the shapes
the colours        lib/look, and the colour and the mark of each kind of row
the gaps           lib/desk/3-lay/14-fill.go:/gap :=/, between two groups
the window's keys  cmd/wm/7-window/12-input/09-windowkeys.go
tmux's half        tmux/conf
```

A new command is a script in sh/. Its first line says whose tools it works by: `9 rc` is Plan 9's sed, awk and grep, and `u sh` the system's. So it is right whoever starts it. Your own program it starts by spawn or pause, which say u, or the program would get the script's tools. build, install and needs say neither, for they run before plan9port is there.
