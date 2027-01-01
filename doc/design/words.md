# words: why each word of the language is so

`doc/design/language.md` is the language, whole. Here is why its words are as they are, and what they do at their edges.

Two ideas carry the rest:

- **A noun is an address, in plain text**, so the output of any tool is full of nouns, and a verb needs no menu of what it can act on.
- **A verb refuses before it changes anything.** One gate, `sh/nouns`, works out every noun first for the verbs that change things: m, p, y, x and X.

## Nouns

**One script knows what a name means**, `sh/c`, and a verb asks it once (`sh/c:/a noun is five lines/`): the kind, the address whole, the thing alone, its place, and where its text is. So an address, a pronoun or a kind that is added there is known to every verb, and no two can read one name in two ways:

```
c -n r README.md:21    line   /home/ann/sys/README.md:21   /home/ann/sys/README.md   21   ...
c -n o %fm             name   %fm   fm   fm   fm
```

A verb that loses nothing may have a guess, a word as a tool printed it. One that changes something takes an address as it stands, or refuses (`sh/c:/guess is exact/`).

A link is a noun of its own: said by its name, or as this, X takes the link, and what it leads to stays. Its lines are the text's, by whichever name (`sh/c:/named is a path/`).

To find is to make a noun, so f and s print addresses, and no verb is glued to them: e $(f review.json).

## Pronouns

A pronoun is a noun like any other, so a verb takes it, x plan.md gone, and no new thing can have its name. Every tool shares one this. A file, cur, holds it, one address, and a click, a move in fm and a verb's noun all write it. Only o leaves it, for what a desk cannot show: a PDF, a url or a commit.

- There is one cur a window, for that is what you see at once. A group is too small, for fm in one and the shell in another must mean the same, and the machine is too big, for two projects would trade it.
- cur follows what the verb made: a move's new address, a copy's, a new file's. Only desk, these, marks and gone leave it where it is, for they are about the things you work on, and a verb says them by their own names, desk:3 or gone/plan.md, which mean the same in any folder. A remove makes nothing. In a text cur goes to the line that came up, so X this again takes that one, as x d . does in ed, and in fm to the next row. A file removed by a word leaves cur where it was, for the folder that held it would be what the next X this takes. X says where the thing is now, in gone, so its answer is the way back: x $(X plan.md) . changes nothing.
- A verb reads cur once, as it starts, for someone else may move it meanwhile.
- these is the way you chose, and - is the way you came: one place, what cur was before c moved it (`sh/c:/cur moved, what it was is prev/`), so one key goes back and forth, as cd - does. A move in fm, in ed or in a view is not c's. So you follow a link, read on, and - is still the line of the link. Further back is a list you make: m at each place, then r marks | p these.
- c prints it without its line, so that any tool can take it: git add $(c). To a verb say this, X this, for X $(c) would remove the file and not the line.
- It is not the shell's folder. That is one process's, knows no line, and is where you stand, not what you mean. The names a shell has printed are read from it too, so it moves only when you say so: cd $(c).

## Verbs

A letter takes every noun that has its verb, so X README.md removes a file and X %1 closes a terminal. X of a group, %shell, takes all in it, as of a folder; but r, o, p and e need one text, and mean the tab that shows. cp, mv, rm and touch work as they always did.

## Sentences

```
by hand          typed                        what comes of it
left click       c README.md:21               every tool goes to line 21
right click      o README.md                  it opens
- README.md:21   c -                          back to where you were
middle click     p %1 README.md               its name is at the prompt there
enter in ed      r this | p %python3          python there runs what this is
the key d        d README.md                  what changed in it
a name on a tag  o %diff                      the diff, and you are in it
+                o $(t %)                     a new terminal, and you in it
the keys ` 7     o %7                         that terminal, and you are in it
a drag of a tab  x %2 %sys                    it is a tab of that group
out of its tag   x %2 desk                    and here a group of its own
the keys ` ]     o %]                         the next tab, and you are in it
the keys ` e     e %                          all it has said, in ed, where
                                             your keys are in that terminal
a drag in fm     ls a.md b.md | p these       they are these
a drag of a tag  p desk:2 'fm  9,1 36x37'     the group stands there
×                X %1                         it closes, and × does not ask

                 e $(f review.json)          one sentence in another
                 r a:3,4 | sort | p a:3,4    a block, sorted
                 s TODO a | X                every hit goes, at once
                 echo make | p %1            make runs there
                 i %ed                       what ed can be asked
```

Enter is the first verb of what you stand on: it opens a row, and it runs a line of ed's text, for ed shows it already.

## Rules

```
letter    a verb is one letter, as a key and in the shell; in ed, letters type
click     a word you click is only a name, so marks is then a file, and a dash
          that starts a line is no way back
follow    a tool with no noun follows this, by the part it knows; with one,
          it stays
show      only o and e move you, and x, as you go with what it moves; the rest
          show, and leave you there, or what you type next goes to the wrong
          tool. a key in fm goes where it leads
print     into a pipe or $( ), r, d, h and i print what they show, and move
          nothing you see (`sh/lens`)
why       a verb that could not says why, by its letter, and changes nothing
ask       a verb asks for a word it lacks, before it loses anything, and before
          it types where someone works, or closes what runs, by its name or by
          its line of the desk, for nothing brings that back; p desk does not,
          for you wrote the whole text. y, one key, is yes, and any other no. a
          word that can be undone does not ask, for you said its noun; a key
          that takes a thing does, for a slip says nothing, and only the last
          one can be undone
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
- **Undo is a noun.** gone is a folder, so the words you know bring a thing back: x gone/plan.md . a file, and r gone/plan.md | p plan.md a text, as r gone/desk | p desk the desk. That p takes the text it replaces, so said again it is redo. A text that lost a line is kept whole, for a line alone would not say where it was.
- gone goes one step back, and is a window's own. Many steps are what git is for. What eds end with unsaved joins what is there, for those of a desk end at once, and so does a desk's old text, for to lay the screen anew is no second thought about a file. That is always gone/desk, so a file of yours called desk is desk.2 there. Everything is lost by one script (`sh/take`), so a key, a word and a script cannot differ.
- What is in gone goes for good, by X gone. rm goes past it, for a secret, or for a folder too big to move to another disk.
- A click takes marks, these and gone for plain words, which they most often are on a screen.
- p types and no more, for someone may be working in that terminal. Return is yours, and echo make | p %1 runs it, because echo ends the line.
- **A program that t % started is there to be talked to**, so p asks nothing there, and each text it is given is a line, and runs. Which program it is makes no difference: python3, psql or node. Its answer stays in its terminal, for r %python3 to print.
- **y and x are one verb but for what is left behind**, so both take their place in the sentence, as its last word, and one script does both (`sh/carry`). What is copied and not put yet is a key's half sentence, fm's own, and no noun.
- **The screen is a noun.** desk is the text that it is drawn from, a line a group and a line a tab (`lib/desk/README.md`), so the words that change a text move a group, add one and close one: e desk, X desk:9, s TODO | lay grid | p desk.
- What runs is a noun, so the words you know work on it too. x moves a tab as it moves a file, and a group is its folder: x %2 %sys puts it in there, x %2 desk out on the desk, and x %2 %tests, which nothing is called, gives it that name. So t %build make calls the tab that runs make build, and t %sys/ makes a group, with a terminal, for a group with no tab would itself be one. A name on a tag that has not run yet is a noun as well, and o and r start it.
- A tab that a program fills with a window of its own is a terminal still, so no word is new: each means there what it means of any terminal. What the window shows is a picture, and no text for r to print.
- A tool takes an address as far as it understands it. At note:3 fm goes to the row, ed to the line. At a commit fm stays on its row, ed has nothing to edit and says so, the diff is what it changed, hist is on its row, and read says it has none.
- A word names what is done, and any program may do it: ol answers r, i, d and h, and ed answers e.
- A tool has verbs of its own, save in ed, and i %ed lists them. A message says one by name (`doc/design/view.md:/## A verb by name/`). What a letter says is said of the noun: y README.md copies it, whether or not fm runs.
- A standard where there is one, and ours only where there is none. Markdown, Mermaid, JSON, file:line and $WINDOWID are others'; cur, the letters and repo:hash are ours.
- bash is where a sentence is typed, and fm is where it is a key.
