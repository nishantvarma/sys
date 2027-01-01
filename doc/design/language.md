# language: a verb, a noun and words

**What you can see, you can say.** This page is the whole language. A key, a click and a typed word say the same sentence, so what your hand does here, a script or an agent can say too.

```
verb [noun] [words]

d              what changed in this
r plan.md:3    what line 3 says
x %2 %sys      terminal 2 goes to the group sys
```

A verb takes an address and says one, so one sentence fits in the next, and the shell is all the grammar there is: $( ) puts a noun in a sentence, and a pipe brings many, a line each.

## Nouns

**A noun is an address: where, then what.** % before a name says that it runs.

```
a file, a folder    plan.md   doc/design
lines               plan.md:3   plan.md:3,5   plan.md:/fence/
                    plan.md:/pear/,/fence/, from the one to the next other
a commit, a url     HEAD   https://example.org
what runs           %1   %read   %sys/1, the tab 1 of the group sys
a window            0x2c00007, as %zathura is, where its line says so
a group             %sys
the desk            desk, the text that the screen is drawn from

this                what you pointed at last; say nothing, and it is meant
these               the ones you chose
marks               the ones you kept
gone                what was taken last
-  ]  [             where you were, the next of these, the one before
%                   what your keys are in; %- was shown before it in its
                    group, %] and %[ stand beside it
```

**Nouns are one tree, and an address is the way down it**: a folder, a file, a heading, a line. So two keys go through all of it, right for in and left for out, from fm into read and back, and the top line of each shows the way, each name on it a place to click.

```
doc  >  doc/design  >  doc/design/mouse.md  >  doc/design/mouse.md:41
fm      fm             fm, then read           read
```

## Verbs

**There are three, point, read and put, and each letter is one of them said more closely.** It means the same on whatever it takes, a file, a line or what runs.

```
point   c   select    it is this
        m   mark      kept in marks
read    r   read      what is in it, or what it shows
        d   diff      what changed in it
        h   hist      the commits that made it
        i   info      what it is, and what it can do
        o   open      in its own tool; what runs, you go to it
        f   find      files, by their names
        s   search    lines, by what they say
put     p   put       words in its place, or at its prompt
        e   edit      by hand
        t   create    a file, a folder; t % is a terminal, t %sys/ a group
        y   copy      to a folder, or a new name
        x   move      to a folder, a new name, a group, or desk, which is out
                      of its group
        X   remove    to gone; what runs is closed
```

Where a thing has nothing for a verb, the verb refuses it: c, m, d, h, y, s and f take nothing that runs, x and y no line, r and e no commit.

## The desk

**The screen is a text too: a line a group, and under it a line a tab.** So the verbs above change it as they change any text, and what your hand does is written there.

```
= work                the shape of the desk, by its name
view  = edit | read   a group, and which of its tabs show
  edit  ed            a tab, and what it runs
  diff  -  ol diff    - is away, + has the whole room
shell  40,9 90x20     where your hand put it: column and row, and its size
```

```
a | b     a / b     side by side; one above the other; ( ) parts a part again
_                   the next name that the shape does not say
a:25  a*2  a>60     25 letters; two shares of the room; one share, 60 at least
_>80+               as many as fit, 80 letters each at the least
```

lay pours a text into a shape, and what only a screen has are words of fr: fr away, fr full and fr loose, each there and back, and fr names, which says what runs.

## Say it

Each of these is run as sys is tested, and says what stands under it. A verb that changes a file says its whole address, which means the same in any folder; the folder is /home/ann here. This is plan.md, and after it the desk:

```
$ r plan.md
buy pear
TODO call bob
buy apple
TODO fix fence
done
$ p plan.md:3 buy plum
/home/ann/plan.md:3
$ r $(p plan.md:5 all done)
all done
$ s TODO plan.md
plan.md:2:TODO call bob
plan.md:4:TODO fix fence
$ s TODO plan.md | X
gone/plan.md:2
gone/plan.md:4
$ r plan.md
buy pear
buy plum
all done
$ r plan.md:1,2 | sort -r | p plan.md:1,2
/home/ann/plan.md:1,2
$ x plan.md old.md
/home/ann/old.md
$ r old.md:1
buy plum
```

```
$ r desk
= work
fm
view    = edit
  edit  ed
  read  ol read
shell
  1     $SHELL
$ t %
%2
$ x %2 %view
%2
$ r desk:3,6
view  = 2
  edit  ed
  read  ol read
  2  $SHELL
$ X %2
$ r desk | lay grid | p desk
desk
$ r desk:1
= grid
$ fr names
%fm: fm fm shown
%edit: ed view keys
%1: bash shell shown
```

## What always holds

`cmd/fr/test/law_test.go` and `cmd/fr/test/running_test.go` are these, run:

```
opposites   r A | p A changes nothing, for what is stored, but p refuses an
            empty text; to type a thing again, where a program runs, is a new
            act
answers     a verb that changes a thing says where it is now, and that is this;
            but desk, these, marks and gone leave this where it was
several     each noun is what it was as the verb began, though the first change
            moves the rest; if one is wrong, none is touched
whole       no lines named is all of them, and a line is a block of one
no guess    a verb that changes a thing takes an address, or refuses; the
            others lose nothing, and may guess at a word
no loss     t, y and x write over nothing; what X and p take is in gone, as it
            was, till they take again
one name    a name means one thing, whatever verb is before it; but of a group,
            %sys, r, o, p and e mean the tab that shows, x and X the whole
your keys   only o, e and x move them
why         a verb that could not says why, by its letter, and changes nothing
```

Why each word is so, and what it does at its edges, is in `doc/design/words.md`. How to use them, with every key, is in `doc/usage.md`.
