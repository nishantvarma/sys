package test

import (
	"os"
	"os/exec"
	"testing"
)

// asks are the verbs that ask a frame, each with what it needs said.
var asks = [][]string{
	{"hand", "ls"},
	{"panel"},
	{"read", "shell"},
	{"tab"},
	{"tab", "next"},
	{"type", "shell", "make"},
}

// TestReply: told gio's window, the verbs say when it gives no answer.
func TestReply(t *testing.T) {
	env := append(os.Environ(), "HOME="+t.TempDir(), "TMUX=",
		"TMUX_PANE=", "FR_WINDOW=none")
	for _, words := range asks {
		c := exec.Command(fr, words...)
		c.Env = env
		out, err := c.CombinedOutput()
		want := text("the window gave no answer")
		if err == nil || string(out) != want {
			t.Errorf("%v: %q, %v; want %q and a failure", words,
				out, err, want)
		}
	}
}

// TestOutside: in no tmux and told no window, a verb says it is in no frame
// and does nothing, though tmux, with $TMUX unset, finds a server with a frame
// on it: the frame stays as laid, its shell's screen as it was.
func TestOutside(t *testing.T) {
	h := hosted(t)
	h.open()
	walk(t, h.held, []step{{func() {}, laid}})
	now := func() string { return h.held() + h.screen(h.shown("shell")) }
	still := now()
	for _, words := range append(asks,
		[]string{"close", h.window, h.shown("fm")}) {
		c := exec.Command(fr, words...)
		c.Dir, c.Env = h.dir, append(h.env, "TMUX=", "FR=",
			"FR_WINDOW=")
		out, err := c.CombinedOutput()
		want := text("not in a frame")
		if err == nil || string(out) != want {
			t.Errorf("%v: %q, %v; want %q and a failure", words,
				out, err, want)
		}
		if got := holds(now, still); got != still {
			t.Errorf("%v: got\n%s\nwant\n%s", words, got, still)
		}
	}
}
