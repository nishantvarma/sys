# Criteria: wm -m manages every window, as sys's desk

What `wm -m` must do before a person can live in it, for the one who builds it and the one who checks it. Look up a cell by its name. Where two parts disagree, Language decides.

The case, carried through: `web  firefox` is a line of the desk, and %web is its address. Beside it stand `video  mpv --wid=$WINDOWID talk.mkv`, which is a slot (`cmd/wm/README.md:/has a slot/`), and a zathura that no line started.

## Language

### A window lies over its tab's terminal

```
web  firefox        the line starts firefox, and names it %web
  its terminal      what firefox says, and what is typed to it
  its window        what firefox draws, over the terminal while there is one
```

**%web means what the line runs, whichever way that draws**: in its terminal, in a slot, or in a window of its own. A window that no line started is a tab too, and lacks only the terminal. Your keys are in a tab if what you type goes there.

```
what comes                            what it is on the desk
a window of a line's program, while   that line's tab, over its terminal, if no
its tab has none                      return was typed there before
a dialog                              a part of its window's tab, with no line
a splash                              the same, or where its program has no tab
                                      yet, in the middle of the screen
any other window                      a tab with a line of its own, the last
a menu, a tip, dmenu, the lock        nothing: X11 shows it without asking wm
```

### What you say, and what it answers

Each word is sys's own, in the order of `doc/design/language.md:/## Verbs/`:

```
r %web               it shows, and your keys stay where they are
r %web | cat         all that firefox has said on its terminal
i %web | cat         what it is: these rows first, each while it has one
                       title    Example Domain — Mozilla Firefox
                       class    firefox
                       window   0x3a00007
                       process  4321
o %web               it shows, and your keys go to it
p %web yes           yes is typed on its terminal; p asks first, as of any
                     program that t did not start
e %web               what r prints, as a text in ed
t %plan zathura plan.pdf
                     %plan, a new tab where the terminals are, out of sight
x %web %shell        %web, now a tab of the group shell
x %web %net          %net, its new name
x %web desk          %web, a group of its own again
X %web               asks you for a y, then asks the window to close
c m d h f s y        refuse it, as they refuse all that runs

fr names             a line for it, %web: firefox web shown
fr away %web         it goes out of sight, or comes back; firefox runs on
fr full %web         it has the whole room of the desk, or gives it back
fr loose %web        it lies over the others, or is among them again
%                    it, while your keys are in it or in its dialog
%-  %]  %[           its neighbours, as of any tab
desk:11              its line, which r, p and X take as any other
```

- %video answers as %web does, but `X` closes it as a terminal, for a slot has no window to ask.
- %zathura answers as %web does, but `r` into a pipe, `e` and `p` refuse it, each by its letter: `r: %zathura has no terminal, for no line started it`.
- `rings` is the one new word. `fr names` says it of a tab that asks for you, and no old word says that.

A script or an agent starts a program, waits for its window, reads its title and closes it, by the same words:

```
$ t %plan zathura plan.pdf
%plan
$ until i %plan | grep '^window'; do sleep 1; done
window   0x2c00007
$ i %plan | grep '^title'
title    /home/ann/plan.pdf
$ echo y | X %plan
```

By hand, the backtick is the prefix, as now:

```
` and a key          what it does on any tab: ` x closes it, ` e has what it
                     said in ed, ` f1 gives it the room, ` f11 the screen
` `                  types one ` in firefox
any other key        is firefox's, f1, f11 and f12 too
a button             is firefox's in its window; on its tag, on the line around
                     it and on the ground it is the hand's
```

### What is settled, and why

The todo's open points come first, and then the rest in the order of the cells.

- **The key that types a backtick in a program** is the backtick again, after the prefix. It is so in the window and in tmux today, and one habit then works everywhere.
- **More desks**, each a text of its own, are not in this run, for what is there says it already. A group may hold groups (`lib/desk/README.md:/the outermost one/`), so a desktop of today is a group, and the shape `= _` shows one of them at a time. A click on its name goes there, and `x %web %code` sends a window there.
- **r and p of a window that a line started** are its terminal's, as they are of a slot, for one name must mean one thing. So two rows of the todo go, `doc/todo/02-manage-windows/README.md:/r %web/` and the one under it. Nor does the terminal come to the front as it writes, as a view's console does (`cmd/wm/README.md:/comes to the front/`), for a browser writes all day.
- **r and p of a window that no line started** are refused, for it has no terminal. Its title is in `i`, which says what a thing is. `r` says what is in it, and X11 does not know that.
- **The line of such a window** is its class, in small letters, and X11's own number for it: `zathura  0x2c00007`. A command there would start a second zathura when the text is next read. The number starts nothing, and every tool of X11 takes it. Where %zathura means a tab already, by its name or by what that runs, this one is `zathura.2`.
- **A window that you ask for at a prompt**, a shell's or python3's, has a line of its own, so that the prompt stays in sight. You ask by a return, so a return typed on the terminal tells the two apart.
- **Your keys stay where they are when a window comes**, unless they were in a window of the same program. dwm moves them to each new window. But an agent opens programs beside you here, and what you type next would go to the wrong one (`doc/design/words.md:/what you type next/`).
- **A terminal under a window is none** to what looks for one: `t %`, the prefix and c, and a middle click. They take the last other one that had your keys, for nobody sees what goes to the one below.
- **Full screen changes no line of the desk**, for it is the program's wish and no place that you gave. It lasts while your keys are in that tab, and the desk lies under it as it was. f11 gives it to any tab, for the desk has the whole screen already.
- **A second screen** stays bare in the musts, and is used in the later cell **screens**. One is enough for a day, and no window then stands where nobody looks.
- **wm takes one key from a program, the prefix, and the key after it.** So f1, f11 and f12, the window's today, are wm's only after the prefix. One rule is easier to keep in mind than a list.
- **`X` asks, and sys ends no window by force**, for only the program knows what it holds unsaved. Where the window stays, `X` names the command that ends it, and the system has that one already.
- **How long a line stays.** One that you wrote stays when its program ends, with what that said last, as now. One that wm wrote goes with its window, as a shell's line goes with the shell (`lib/desk/README.md:/ends by itself/`).
- **Only q and y in fm end the desk.** Today it ends with fm, however that ends (`lib/desk/README.md:/The desk ends with/`). But a fault in fm may not close your browser.

## Cells

The order is a window's life: wm starts, a window comes, it stands, your keys are in it, you speak to it or it asks, it goes, and wm ends. Each cell says what is there and done, and under it the exact want.

**Must** is the least with which a person can live in it for a day. **Later** is the rest, and says what holds until then.

Where a cell says no other, the desk is the one that every window begins as (`doc/usage.md:/This is what a desk begins as/`), with `web  firefox` as its last line, and your keys are in %1. What a tag, away and loose are is in `doc/usage.md:/## The desk/`. A check runs each cell on an X server in memory, with a HOME of its own.

### wm starts

- **manager**, must: Another window manager runs, and you type `wm -m`.
  - It says `wm: another window manager runs`, ends with status 1, and has changed nothing.
- **before**, must: Two windows of st stand there, the second one iconified, and the text still has the line `zathura  0x2c00007` of a window that is gone. You type `wm -m`.
  - Both st run on, and the text ends in `st-256color  0x1400002` and `st-256color.2  -  0x1600002`, for a window that is iconified is away. The line of zathura is gone.
- **login**, must: Your .xinitrc ends in `until wm -m; do sleep 1; done`, where ~/.xinitrc has `exec bspwm`, and you type startx.
  - The desk is as you left it. What a line runs starts as its name first shows, and nothing else has to be started for it. The loop is there for **crash**: after `exec wm -m`, X11 would end with wm, and every window with it.
- **twice**, later: A window of sys runs on your screen, and you type `wm -m` in a Xephyr beside it.
  - It says `wm: a window of sys runs already`, and ends with status 1, for two would write one desk. Until then, try it with a HOME of its own.

### A window comes

- **line**, must: You click web in the bottom row, and it shows for the first time.
  - The tab shows its terminal till firefox has a window, so that an error can be read. Then the window fills the place under the tag, and has your keys. The text has not changed, and `fr names` says `%web: firefox web keys`.
- **unseen**, must: A script says `t %plan zathura plan.pdf`.
  - It says %plan, and when the window comes nothing on your screen changes. `fr names` says `%plan: zathura shell`, and `o %plan` shows it.
- **launched**, must: You type `zathura plan.pdf &` in %1, or start it by dmenu.
  - The text has one line more, its last, `zathura  0x2c00007`. The window shows, %1 stays in sight, and your keys stay where they were. Where the shape has no room for one more, the group that had your keys longest ago is put away for it, but never the one that has them. Where only that one could go, zathura waits away, and its name rings.
- **second**, must: You press ctrl-n in firefox.
  - The new window has a line of its own, the last, `firefox.2  0x3a00045`, for %firefox means web already. It shows and has your keys, for they were in firefox. %web is the first window still.
- **dialog**, must: You press ctrl-s in firefox.
  - The dialog lies over the middle of %web, at the size that it asks for and whole on the screen. It has your keys, and no line. It goes away and comes back with %web, and `X %web` asks it first. As it closes, your keys are in firefox again. One that comes while your keys are elsewhere leaves them there.
- **splash**, must: You click draw in the bottom row, whose line is `draw  gimp`.
  - The splash lies over the middle of %draw, at its own size, and never has your keys. As it goes, gimp's window fills the place. The text has not changed.
- **menu**, must: You right click in a page of firefox, and after that start dmenu by a key of sxhkd.
  - Each stands where its program puts it, over all else, and has every key till it closes, the prefix too ([pop-up windows](https://xorg.freedesktop.org/archive/X11R7.7/doc/xorg-docs/icccm/icccm.html#Pop_up_Windows)). Neither has a line, and your keys are in firefox after each.
- **loose**, later: A question comes that belongs to no window of the desk, from pinentry say, or a window that has one size only.
  - It lies loose, in the middle and at its own size, and its line says where, `pinentry  52,14 40x12  0x2e00004`. Until then the shape lays it, as any other.
- **forks**, later: The line `ide  code .` starts a program that leaves its work to another process and ends, as firefox does when it starts itself anew.
  - The window is %ide's all the same. Until then it has a line of its own.
- **handover**, later: Firefox runs in %web, and the line `mail  firefox --new-window mail.example.org` starts. This second firefox gives the page to the first one, and ends.
  - The new window is %mail's, for that line asked for it. Until then it has a line of its own, and %mail shows what the second firefox said.
- **welcome**, later: A program opens its main window, and only then closes the welcome window that had the tab.
  - The main window takes the tab, and the line that wm wrote for it goes. Until then it keeps that line, and the tab shows its terminal.

### It stands

- **size**, must: The line `film  mpv talk.mkv` starts, with a window of its own, and mpv asks for the size of its film.
  - It keeps the place that the text gives it, and is told the size and the place that it has ([configuring the window](https://xorg.freedesktop.org/archive/X11R7.7/doc/xorg-docs/icccm/icccm.html#Configuring_the_Window)). So its picture fits, and its menus open at the pointer.
- **over**, must: You drag shell by its tag over the left half of web.
  - All of shell is seen, with firefox around it. A press on shell is shell's, and one beside it is firefox's.
- **full**, must: You press f in the mpv of **size**, or the prefix and f11 in any tab.
  - It covers the whole screen, the tag and the bottom row too, and nothing that comes lies over it but its own dialogs and menus. The text has not changed. The same key again brings each place back as it was. So does the prefix and tab, which goes to another tab, for what you ask for shows.
- **desks**, must: The desk's shape is `= _`, and it has two groups: code, which holds fm, view and shell by the shape work, and web. You click web in the bottom row, and then press the prefix and tab.
  - web has the whole desk, and code is away with all that is in it, which runs on. Then code is back, each place and your keys as they were.
- **plugged**, must: You plug in a second screen, make it the primary one by xrandr, and unplug it again.
  - Each time the desk fills the primary screen, and no group stands outside of it. The text has not changed.
- **screens**, later: Two screens stand side by side, and the desk's shape is `code | web`.
  - The edge between the two parts is where the screens meet. With one unplugged both parts share the other, and the text has not changed. Until then the second screen is bare.
- **bar**, later: A bar asks for 16 pixels at the top, as a dock does ([struts](https://specifications.freedesktop.org/wm/latest/ar01s05.html#id-1.6.11)).
  - The desk is laid in the rest, and the bar has no line and never your keys. Until then a bar is a tab as any other, or lies over the first row, where it does not ask wm.
- **carry**, later: You drag a dialog by the title bar that it draws itself.
  - It goes with the pointer, and lies where you let it go. Until then it stays in the middle of its tab.

### Your keys are in it

- **cross**, must: You move the pointer from %1 into firefox. Later a window comes up under the pointer, which rests.
  - Your keys and the blue line go to web with the pointer. The window that comes takes neither, for only a hand that moves crosses into a tab.
- **press**, must: Your keys are in %1, the pointer rests on a link in firefox, and you press the left button.
  - Your keys are in firefox, and that same press opens the link.
- **prefix**, must: Your keys are in firefox, and Num Lock is on. You press the prefix, and then each key of its table (`doc/usage.md:/### The prefix/`), f1, f11 and f12 among them.
  - Each does what it does on a terminal, and firefox gets neither key. c starts the new terminal in shell, beside %1.
- **backtick**, must: You press the prefix twice in the address line of firefox.
  - One backtick stands there. It came as a key that a hand pressed, and not as an event that a program sent, for some programs drop those.
- **keys**, must: You press ctrl-t, ~, f12, alt-f and super-return in firefox.
  - Firefox gets the first four as you pressed them, and sxhkd the last. wm hears none of them.
- **ask**, must: You press the prefix and g in firefox, type `mail  mutt` and press return.
  - The line stands in the bottom row as you type it, and firefox gets none of it. Then mail shows, and has your keys. Had you pressed esc, nothing would have changed, and they would be in firefox again.
- **input**, must: `o` goes to four programs, one of each kind in ICCCM's table of input ([input focus](https://xorg.freedesktop.org/archive/X11R7.7/doc/xorg-docs/icccm/icccm.html#Input_Focus)).
  - The passive one has X11's focus, the locally active one has it and is told WM_TAKE_FOCUS, the globally active one is only told, and the one without input gets neither.
- **locked**, must: betterlockscreen holds the screen, a program opens a window, and you press the prefix and c.
  - Nothing is seen but the lock, and no terminal starts. Once you have unlocked it, the window is there, with its line.

### You speak to it, or it asks

- **say**, must: Every sentence under Language is said, at a prompt, in a script, and by a key of sxhkd with FR_WINDOW=none.
  - Each answers what stands there.
- **opens**, must: web is away. You right click plan.pdf in %1, and then a url.
  - zathura shows the one, has a line as in **launched**, and has your keys. Then web shows the other and has them, for `o` takes you to what it opens.
- **rings**, must: Your keys are in %1. A terminal rings its bell, or firefox sets its urgent hint or asks to be the active window ([_NET_ACTIVE_WINDOW](https://specifications.freedesktop.org/wm/latest/ar01s03.html#id-1.4.10)).
  - Your keys stay. The tab is shown as one that ended is (`cmd/wm/README.md:/a red name/`), in a colour that no other cue has, till you go there. `fr names` says `%web: firefox web shown rings`.
- **told**, must: xprop looks at the window of %web, and at the root ([root window properties](https://specifications.freedesktop.org/wm/latest/ar01s03.html)).
  - WM_STATE is Normal, and Iconic while web is away. On the root, _NET_SUPPORTED names just what wm does, _NET_SUPPORTING_WM_CHECK leads to a window called wm, _NET_CLIENT_LIST has each window once, the oldest first, and _NET_ACTIVE_WINDOW is the one with your keys, or none.
- **minimise**, later: You press the – that firefox draws itself.
  - It is `fr away %web`. Until then nothing happens.
- **number**, later: You say `o 0x2c00007`, a number that xwininfo printed.
  - It is `o %zathura`, and `r`, `i`, `x` and `X` take a number too. Until then they refuse it.

### It goes

- **close**, must: You say `X %web`, and y.
  - Firefox is asked to close (WM_DELETE_WINDOW), and ends in its own time, for nothing cuts it short. As its window goes, so does the line, and `X` prints nothing, with status 0. The × and the prefix's x do the same, and ask no y. A program that cannot be asked is cut off from X11 ([window deletion](https://xorg.freedesktop.org/archive/X11R7.7/doc/xorg-docs/icccm/icccm.html#Window_Deletion)).
- **twins**, must: Firefox has a second window, %firefox.2, and you close %web.
  - Only the first window goes, with its line. %firefox.2 stays as it was, with all its pages.
- **saves**, must: gimp holds a picture unsaved in %draw, and you say `X %draw`, and y.
  - gimp asks you in its own dialog, and the line stays. Two seconds later `X` says `X: %draw is still there; kill -9 4321 ends it, with all it holds`, and ends with status 1. Nothing is lost.
- **hangs**, must: Firefox answers nothing, as after `kill -STOP 4321`, and you say `X %web`, and y.
  - `X` says of %web what it says of %draw above, and where you pressed × the bottom row says it. Every other tab works on, and web can be put away, moved and shown. Once firefox is killed, web is as in **ends**.
- **dropped**, must: You write the desk anew by `p desk`, and the new text has no line for zathura, and none for %draw, where gimp holds a picture unsaved.
  - Both are asked to close, as by `X`. zathura goes. gimp asks you, and has its line again, the last one, `draw  gimp`.
- **ends**, must: You press ctrl-q in firefox, which a line started.
  - Its window goes, and web shows its terminal, with what firefox said last. The line stays, and your keys are there still.
- **leaves**, must: You press q in zathura, which no line started.
  - Its line goes with it. What was put away for it is back, and your keys are in the tab that had them before.
- **hides**, must: A chat closes its window and runs on in its tray, once while you see it and once while it is away.
  - For wm the window has gone, as in **ends** or **leaves** ([changing window state](https://xorg.freedesktop.org/archive/X11R7.7/doc/xorg-docs/icccm/icccm.html#Changing_Window_State)). When it shows again, it comes as a new one.

### wm ends

- **quit**, must: You press q in fm, and y.
  - Every window is asked to close, but the text keeps the lines that you wrote, for the next login. When the last window has gone, the programs have five seconds more to end, and then wm ends with status 0, as it does in no other way. A window that stays keeps the desk, and the bottom row says of it what `X` would say.
- **fm**, must: fm is ended by `kill -9`, with no q and no y.
  - wm and every other tab run on. fm's tab shows what it said last, and once that is closed, fm in the bottom row starts it again.
- **crash**, must: wm is ended by `kill -9`, and the loop in **login** starts it again on the same X server.
  - Every window that no line started is there still ([reparenting](https://xorg.freedesktop.org/archive/X11R7.7/doc/xorg-docs/icccm/icccm.html#Reparenting)), and has the line that it had. What a line started has ended with its terminal, and starts anew.

## What you can no longer do

Each is there today, in the .xinitrc, sxhkdrc and bspwmrc in use. The order is that of its files, .xinitrc, bspwmrc and sxhkdrc, and last stands what no file says.

- **See your wallpaper.** The desk covers the screen, and its ground has grey dots.
- **Have a new window halve the one you are in, and take your keys.** The desk's shape has a place for it, and your keys stay. What you start by the prefix and g has them, and so has what sxhkd starts by `o`: for super-return that is `o $(t %)`, and for super-p `n=$(dmenu_path | dmenu) && o $(t % $n)`.
- **Use a second screen.** The later cell **screens** does. Until then it is bare.
- **Move or size a window by super and a drag anywhere in it.** Drag its tag, or the line around it, or the edge between two. A dialog cannot be moved until the later cell **carry**.
- **Keep 16 pixels at the top for your bar.** The later cell **bar** does. Until then a tab can print what you look at there, `clock  watch -n 60 date`.
- **Swap two windows by a key.** Trade their two lines in `e desk`.
- **Size a window by a key.** Drag its edge, or write its share in the shape, `a*2`.
- **Move a floating window by a key.** Drag its tag, or write its place on its line.
- **Kill a program by the key that closes it.** The prefix and x asks, and `kill` ends.
- **Turn a split by a key.** Write / for | in the shape.
- **Have nine desktops that are there before you need them, each a number.** A group that holds groups is one, as in the cell **desks**, and it has a name.
- **Go to the desktop beside by ctrl, alt and an arrow.** Click its name in the bottom row. The one before is the prefix and tab.
- **Start the manager anew while all runs on.** Nothing does this yet, and it is `doc/todo/01-keep-running.md`.
- **Run a script that talks to bspwm.** foc and resize do, by what sxhkdrc says to them. bar, cl, switch, watchwin and wp are not in the .xinitrc, sxhkdrc and bspwmrc in use, so look into them before you change the login.
- **Type a backtick by one press.** It takes two, in every program.
- **Be taken to a program that asks for you**, as to the browser after a link in a chat. Its name rings, and you go there.
- **Have a window with no row above it.** That row is its tag, and full screen hides it.

The rest has another key or button. super and an arrow is the prefix and an arrow, alt-tab and ctrl-tab are the prefix and tab, super-m is the prefix and f1, super-f and f11 are the prefix and f11, super-d and super-t a right click on the tag, super-minus the – on it, and super-shift-q is q and y in fm.

Two things are yours to do before you change the login, whose new line is in the cell **login**. Nobody reads bspwmrc any more, so what you still want of it, xss-lock above all, has to stand in your .xinitrc. And take the lines that call bspc, foc or resize out of sxhkdrc, for a key that sxhkd holds reaches no program: f11, ctrl-tab, and alt with tab or an arrow. Its other lines work on, and with FR_WINDOW=none a key of it can say any sentence.

## Laws

All are musts, and hold after every step, on every desk and with every program. A check takes a thousand steps at random, each a sentence, a key, a press, or something that a test program does. The first step that breaks a law is a new cell.

- **named**: No window is ever out of sight without a line of the desk that names it, or names the tab that it is a part of. Only a splash needs none, for it goes by itself. No window has two lines, and no line has the number of a window that is gone.
- **placed**: A tab that shows has its window in just the place that the text gives it, and one that does not show has none in sight. Only full screen covers more.
- **one**: The tab that `fr names` calls keys, the one with the blue line and the one with X11's focus are the same. Only a program that takes no keys is without the focus.
- **yours**: Your keys go to another tab only by your hand, by `o`, `e` and `x`, with a new window of the program that has them, or as their tab goes out of sight. A program that takes X11's focus for itself loses it at once.
- **alone**: A key goes to one alone: to wm, to the program that has your keys, or to one that has asked X11 for it, as sxhkd does. While a menu or a lock holds the keyboard, every key is its own.
- **kept**: Only `X`, a line that is left out or runs another, and the end of the desk ask a program to end. After any other step each window has the number that it had, and its program runs on. wm hangs up only what has no window.
- **back**: Away, full, loose and full screen, each done twice, leave the text and every place as they were.
- **same**: What `doc/design/language.md:/## What always holds/` says of what runs is true of a window.
- **stands**: Nothing that a program does harms wm, and `fr names` answers within 100 ms all the while. The program may be killed between two requests, hang, ask for 0 by 0 or 60000 by 60000, have no class, have a title of a megabyte or with a line break in it, or open 300 windows. Only one that grabs the whole X server stops wm, for it stops all.
- **free**: However wm ends, it takes no window with it that no line started.

## Cost

A check measures it on an X server in memory, 1920 by 1080, and takes the middle of a hundred tries. The first number is what to expect before you look (`doc/rule/programming/cost:/say what it should take/`), the second the most that it may be.

```
                                               expected        at most
a window, from its wish to show till it        10 ms           50 ms
stands in its place
the prefix and a key, till your keys and        5 ms           20 ms
the blue line have moved
a start, with 20 windows there already        100 ms          500 ms
a minute in which mpv plays and you rest        0 s            0.1 s of CPU
memory for 20 windows that no line started     20 kB            1 MB
memory for one that a line started             a terminal's     6 MB
memory after 1000 windows came and went        as before        1 MB more
lines of Go, without tests, comments and      700            1000
blank ones
```

- wm keeps no picture of a window, so one costs its name, its number and its title. One that a line started costs its terminal too (`doc/design/state.md:/A full history/`).
- dwm is one file of 2175 lines (https://git.suckless.org/dwm/files.html), with a bar, layouts and keys, and those sys has already.
- wm -m adds no process, no library but X11's own, no file of state and no setting.
- The language grows by one flag, -m, one kind of address, X11's number, one word, rings, and four rows of `i`.

### Left out on purpose, and who does that work

First stand the programs of others, then what sys has already, and last what nobody does.

```
the lock                    xss-lock and betterlockscreen
the launcher                dmenu, which has only to print a name
any other key               sxhkd
the tray                    a tray program
notices                     dunst, which draws them over all by itself
shadows, see-through        picom
an end by force             kill, or xkill where no process is known
keys sent to a window       xdotool
what is in a window         its program: mpv and zathura have a way in

a title bar                 the tag has the name, and i the title
rules for a program         its line, which says where it stands
a file of settings          the source
what runs, kept as wm ends  reads/sys/doc/todo/01-keep-running.md

size hints, maximise,       nobody: the text says where a window stands
always on top, icons
```
