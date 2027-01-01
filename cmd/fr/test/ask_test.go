package test

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// asks are the words that ask a host, each with what it needs said.
var asks = [][]string{
	{"add", "make"},
	{"go", "shell"},
	{"hand", "ls"},
	{"loose", "shell"},
	{"names"},
	{"press", "×"},
	{"read", "shell"},
	{"type", "shell", "make"},
}

// told is what fr's words say to one told sys's window, whose home this is.
func told(home string, words ...string) string {
	c := exec.Command(fr, words...)
	c.Env = append(os.Environ(), "HOME="+home, "TMUX=", "TMUX_PANE=",
		"FR_WINDOW=none")
	out, err := c.CombinedOutput()
	if err != nil {
		return string(out) + err.Error()
	}
	return string(out)
}

// TestReply: told sys's window, the words say so when there is none, and when
// it gives no answer.
func TestReply(t *testing.T) {
	none, mute := t.TempDir(), t.TempDir()
	at := filepath.Join(mute, ".local/state/sys/socket/none")
	os.MkdirAll(filepath.Dir(at), 0o700)
	l, err := net.Listen("unix", at)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		for c, err := l.Accept(); err == nil; c, err = l.Accept() {
			c.Close()
		}
	}()
	for _, words := range asks {
		say := strings.Join(words, " ")
		same(t, say+", no window", told(none, words...),
			lines("fr: no window shows the desk", "exit status 1"))
		same(t, say+", no answer", told(mute, words...),
			lines("fr: the window gave no answer",
				"exit status 1"))
	}
}

// TestText: a word that only changes the text of the desk is done on that
// where no window shows it.
func TestText(t *testing.T) {
	home := t.TempDir()
	const at = ".local/state/sys/desk/none"
	plant(t, home, map[string]string{at: "= work\n" +
		"fm  9,9 9x9\nshell\n  1  make\n"})
	for _, c := range []struct{ words, said, desk string }{
		{"loose fm", text("%fm"), "= work\nfm\nshell\n  1  make\n"},
		{"loose fm", lines("fr: no window shows the desk",
			"exit status 1"), "= work\nfm\nshell\n  1  make\n"},
		{"away shell", "", "= work\nfm\nshell  -\n  1  make\n"},
		{"show shell/1", "", "= work\nfm\nshell  = 1\n  1  make\n"},
		{"full fm", "", "= work\nfm  +\nshell  = 1\n  1  make\n"},
		{"close build", lines("fr: build names nothing",
			"exit status 1"),
			"= work\nfm  +\nshell  = 1\n  1  make\n"},
		{"nope", lines("fr: no word nope, but add away close full go "+
			"hand loose move names press read show type what",
			"exit status 1"),
			"= work\nfm  +\nshell  = 1\n  1  make\n"},
		{"move 1", lines("usage: fr move TAB GROUP",
			"exit status 1"),
			"= work\nfm  +\nshell  = 1\n  1  make\n"},
		{"move 1 fm", text("%1"),
			"= work\nfm  +  = 1\n  fm\n  1  make\n"},
		{"close 1", "", "= work\nfm  +  = _\n  fm\n"},
	} {
		said := told(home, strings.Fields(c.words)...)
		same(t, c.words, said, c.said)
		b, _ := os.ReadFile(filepath.Join(home, at))
		same(t, c.words+", the text", string(b), c.desk)
	}
}

// TestOutside: in no tmux and told no window, a word says that there is no
// desk and does nothing, though tmux, with $TMUX unset, finds a server with a
// desk on it: the desk stays as laid, its shell's screen as it was. In a
// window of tmux that is no desk's a word reaches the last that was opened to
// ask it, or to type there, and no other word does, for this is another here.
func TestOutside(t *testing.T) {
	h := hosted(t)
	h.open(work)
	now := func() string { return h.held() + h.screen(h.pane("shell/1")) }
	walk(t, h.held, []step{{func() {}, laid}})
	still := now()
	none := text("fr: no desk here; run fr", "exit status 1")
	names := text("%fm: fm fm keys", "%edit: ed view shown",
		"%1: bash shell shown")
	pane := h.tm("list-panes", "-t", "main", "-F", "#{pane_id}")
	for _, c := range []struct{ words, here string }{
		{"names", names},
		{"read fm", text("in fm")},
		{"type note 1", text("fr: note names nothing",
			"exit status 1")},
		{"add make", none},
		{"away shell", none},
		{"close shell", none},
		{"full fm", none},
		{"go shell", none},
		{"loose shell", none},
		{"move 1 view", none},
		{"press shell", none},
		{"show read", none},
	} {
		words := strings.Split(c.words, " ")
		same(t, c.words+", in no tmux", h.outside(words...), none)
		same(t, c.words+", in tmux", h.fr(pane, words...), c.here)
	}
	same(t, "the desk", holds(now, still), still)
}
