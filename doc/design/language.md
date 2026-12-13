# language: a verb, a noun and words

**What you can see, you can say.** You point at a thing, read it, or put something in it, and a key, a click and a typed word say the same sentence, so what a hand does here, a script or an agent can say too.

```
verb [noun] [words]

d              what changed in this
e README.md    edit it
p %10 make     type make in terminal 10
```

With no noun, a sentence is about this, the thing you pointed at last.

Four ideas carry the rest:

- **A noun is an address, in plain text**, so the output of any tool is full of nouns, and a verb needs no menu of what it can act on.
- **A verb takes an address and says one**, so one sentence fits in the next.
- **The shell is the grammar.** $( ) puts one noun in a sentence, and a pipe brings many. sys adds the words, and no syntax.
- **A verb refuses before it changes anything.** One gate, `sh/nouns`, works out every noun first for the verbs that change things: m, p, y, x and X.

## Nouns

A noun is anything with an address, and an address says where, then what. Its kind says which verbs it takes. % says that it runs, as in bash, so %fm is the fm on your screen, while fm may be a file.

```
file        README.md
folder      doc/design
line        README.md:21       or by its text, README.md:/The primitives/
block       README.md:21,24    a paragraph, a function, a hunk
commit      HEAD               or with its repository, .:HEAD
url         https://example.org
terminal    %10                or by its label, %api
tool        %fm
```

**One script knows what a name means**, `sh/c`, and a verb asks it once (`sh/c:/a noun is five lines/`): the kind, the address whole, the thing alone, its place, and where its text is. So an address, a pronoun or a kind that is added there is known to every verb, and no two can read one name in two ways:

```
c -n r README.md:21    line   /home/ann/sys/README.md:21   /home/ann/sys/README.md   21   ...
c -n o %fm             tab    %fm   fm   fm   fm
```

A verb that loses nothing may have a guess, a word as a tool printed it. One that changes something takes an address as it stands, or refuses (`sh/c:/guess is exact/`).

A link is a noun of its own: said by its name, or as this, X takes the link, and what it leads to stays. Its lines are the text's, by whichever name (`sh/c:/named is a path/`).

To find is to make a noun, so f and s print addresses, and no verb is glued to them: e $(f review.json).

## Pronouns

```
this     say nothing, or this where it has to be said: x this doc
these    the ones you chose in fm, each of them: X these
gone     what a word or a key took last: x gone/plan.md .
-        where you were, as in cd -: r -
] [      the next of these, and the one before: c ], or r ] to read ahead
%        the terminal or tool you are in; %next, %previous and %- are
         the same for what runs
```

A pronoun is a noun like any other, so a verb takes it, x plan.md gone, and no new thing can have its name. Every tool shares one this. A file, cur, holds it, one address, and a click, a move in fm and a verb's noun all write it. Only o leaves it, for what a frame cannot show: a PDF, a url or a commit.

- There is one cur a window, for that is what you see at once. A pane is too small, for fm in one and the shell in another must mean the same, and the machine is too big, for two projects would trade it.
- cur follows what the verb made: a move's new address, a copy's, a new file's. A remove makes nothing. In a text cur goes to the line that came up, so X this again takes that one, as x d . does in ed, and in fm to the next row. A file removed by a word leaves cur where it was, for the folder that held it would be what the next X this takes. X says where the thing is now, in gone, so its answer is the way back: x $(X plan.md) . changes nothing.
- A verb reads cur once, as it starts, for someone else may move it meanwhile.
- these is the way you chose, and - is the way you came: one place, what cur was before c moved it (`sh/c:/cur moved, what it was is prev/`), so one key goes back and forth, as cd - does. A move in fm, in ed or in a view is not c's. So you follow a link, read on, and - is still the line of the link. Further back is a list you make: m at each place, then r marks | p these.
- c prints it without its line, so that any tool can take it: git add $(c). To a verb say this, X this, for X $(c) would remove the file and not the line.
- It is not the shell's folder. That is one process's, knows no line, and is where you stand, not what you mean. The names a shell has printed are read from it too, so it moves only when you say so: cd $(c).

## Verbs

All of them grow from three, point, read and put, and each is said one way: its letter, then its noun.

```
point   c   select    it becomes this
        m   mark      kept in marks, a file, for later
read    r   read      what is in it, or what it shows
        d   diff      what changed in it
        h   history   the commits that made it
        i   inspect   what it is, and what it can do
        o   open      in its own tool; a program runs; a tool, you go to it
put     p   put       words, in its place, or at its prompt
        e   edit      by hand, in ed
        t   create    a new one
        y   copy      to a place: a folder, or a new name
        x   move      to a place, or just these tabs into sight
        X   remove    gone, or closed
```

A letter takes every noun that has its verb, so X README.md removes a file and X %10 closes a terminal. cp, mv, rm and touch work as they always did.

## Sentences

```
by hand          typed                        what comes of it
left click       c README.md:21               every tool goes to line 21
right click      o README.md                  it opens
- README.md:21   c -                          back to where you were
middle click     p %panel README.md           its name is at the prompt below
enter in ed      r this | p %panel            python there runs what this is
the key d        d README.md                  what changed in it
a tab's name     o %diff                      the diff, and you are in it
+                o $(t %)                     a new terminal, and you in it
the keys ` 7     o %7                         that terminal, and you are in it
the keys ` !     x %                          your tab, alone in its slot
the keys ` [     e %                          all it has said, in ed
a drag in fm     ls a.md b.md | p these       they are these
×                X %10                        it closes, and × does not ask

                 e $(f review.json)          one sentence in another
                 r a:3,4 | sort | p a:3,4    a block, sorted
                 s TODO a | X                every hit goes, at once
                 echo make | p %10           make runs there
                 i %ed                       what ed can be asked
```

Enter is the first verb of what you stand on: it opens a row, and it runs a line of ed's text, for ed shows it already.

## Laws

**A verb is no feature with cases of its own.** These hold for every verb and for every address, so a noun that is added later only has to keep them, and `cmd/fr/test/law_test.go` and `cmd/fr/test/running_test.go` are these sentences, run:

```
opposites    r A | p A changes nothing, for what is stored; what runs has
             said its text, and to type it again is a new act
answers      a verb that changes a thing says the address it ended on, so a
             sentence is a noun in the next one: r $(p a:2 word)
several      each noun is what it was when the verb began, though the first
             change moves the rest; if one is wrong, none is touched
whole        no lines named is all of them, and a line is a block of one
no guess     m, p, y, x and X take an address or refuse. the others lose
             nothing, and may guess at a word
no loss      t, y and x write over nothing: what is there already is left.
             what X and p take, and ed's text if it ends unsaved, is in gone,
             as it was, till they take again
one name     a name means one thing, whatever is in front of it: %10 is that
             terminal and no other, while it is open
```

## Rules

```
letter    a verb is one letter, as a key and in the shell; in ed, letters type
click     a word you click is only a name, so marks is then a file, and a dash
          that starts a line is no way back
follow    a tool with no noun follows this, by the part it knows; with one,
          it stays
show      only o and e move you; the rest show, and leave you there, or what
          you type next goes to the wrong tool. a key in fm goes where it leads,
          and where x leaves out your own tab, you go to the first it names
print     into a pipe or $( ), r, d, h and i print what they show, and move
          nothing you see (`sh/lens`)
why       a verb that could not says why, by its letter, and changes nothing
ask       a verb asks for a word it lacks, before it loses anything, and before
          it types where someone works, or closes what runs, for nothing brings
          that back; y, one key, is yes, and any other no. a word that can be
          undone does not ask, for you said its noun; a key that takes a thing
          does, for a slip says nothing, and only the last one can be undone
named     p, t, y, x and X take this only where it is said, X this, or a
          search that found nothing would act on it
piped     m, y, x and X read their nouns from a pipe, a line each, and leave off
          what follows its address, for $( ) breaks a name at its blank and
          loses an empty list; p reads its text there
```

## More of each

- this is one thing. With several, each verb would have to choose, all of them or an error, so several have a word of their own, these.
- A list is lines, each starting with its address, as a search prints its hits. The shell makes it, grep picks from it, and the verb takes it. A line is the smallest thing with an address: sed changes a word in one.
- marks is a file, so the words list it and change it: r marks, e marks, X marks:2. It holds what you chose and no more. Like HEAD, the name works in any folder, and a file really called that comes first, so X * removes only what it shows.
- these is a list as marks is, but a window's own, for it is what you are in the middle of. Where you are in it is this, so c ] and c [ walk it with nothing more to keep (`sh/c:/go to the next of these/`), and every tool that follows this goes along.
- these, said to m, y, x or X, is the rows chosen, as the word says, and not the list. To r, e and p, which take one text, it is the list. marks is always the list, so X marks clears it.
- **Undo is a noun.** gone is a folder, so the words you know bring a thing back: x gone/plan.md . a file, and r gone/plan.md | p plan.md a text. That p takes the text it replaces, so said again it is redo. A text that lost a line is kept whole, for a line alone would not say where it was.
- gone goes one step back, and is a window's own. Many steps are what git is for. Everything is lost by one script (`sh/take`), so a key, a word and a script cannot differ.
- What is in gone goes for good, by X gone. rm goes past it, for a secret, or for a folder too big to move to another disk.
- A click takes marks, these and gone for plain words, which they most often are on a screen.
- p types and no more, for someone may be working in that terminal. Return is yours, and echo make | p %10 runs it, because echo ends the line.
- **A program that t % started is there to be talked to**, so p asks nothing there, and each text it is given is a line, and runs. Which program it is makes no difference: python3, psql or node. Its answer stays in its terminal, for r %python3 to print.
- **y and x are one verb but for what is left behind**, so both take their place in the sentence, as its last word, and one script does both (`sh/carry`). What is copied and not put yet is a key's half sentence, fm's own, and no noun.
- A tab is a noun, so the words you know work on the frame. What a slot shows is said whole, x %2 %7, and never as a change to what it shows, so a sentence means one view, whatever is there.
- A tool takes an address as far as it understands it. At note:3 fm goes to the row, ed to the line. At a commit fm stays on its row, ed has nothing to edit and says so, the diff is what it changed, the history is on its row, and the render says it has none.
- A word names what is done, and any program may do it: ol answers r, i, d and h, and ed answers e.
- A tool has verbs of its own, save in ed, and i %ed lists them. A message says one by name (`doc/design/view.md:/## A verb by name/`). What a letter says is said of the noun: y README.md copies it, whether or not fm runs.
- A standard where there is one, and ours only where there is none. Markdown, Mermaid, JSON and file:line are others'; cur, the letters and repo:hash are ours.
- bash is where a sentence is typed, and fm is where it is a key.
