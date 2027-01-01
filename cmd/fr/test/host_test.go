package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	. "sys/lib/char"
)

// host is a tmux server of the test's own, and the desk on it.
type host struct {
	t              *testing.T
	home, bin, dir string // bin is first on the path; dir is the desk's
	env            []string
	server         string // as $TMUX names it
	window         string // the desk's
	asked          string // where a stub writes, as stubs has it
}

// hosted starts a tmux server, with no desk yet, its session main 200 by 50,
// and kills it when the test ends. It is on tmux's own socket, but in the
// test's home, so it is also the one that tmux finds with $TMUX unset. fr is
// this tree's, for the panes tell it of themselves; fm, ed and ol are
// stand-ins, and env is what the test adds to the environment.
func hosted(t *testing.T, env ...string) *host {
	t.Helper()
	needs(t, "tmux")
	h := &host{t: t, home: t.TempDir(), bin: t.TempDir(), dir: t.TempDir()}
	os.Symlink(fr, filepath.Join(h.bin, "fr"))
	h.asked = stubs(t, h.bin, "fm=stand", "ed=stand", "ol=stand")
	h.env = append(os.Environ(), "TMUX_PANE=", "HOME="+h.home,
		"TMUX_TMPDIR="+h.home, "DISPLAY=", "TERM=dumb",
		"PROMPT_COMMAND=", "PS1=$ ",
		"PATH="+h.bin+":"+os.Getenv("PATH"))
	h.env = append(h.env, env...)
	h.tm("new-session", "-d", "-s", "main", "-x", "200", "-y", "50", "-c",
		h.dir, "sleep 100")
	t.Cleanup(func() { h.ask("kill-server") })
	h.server = h.tm("display", "-p", "#{socket_path},#{pid},0")
	return h
}

// ask runs a tmux command on the server, as a program in it does.
func (h *host) ask(args ...string) (string, error) {
	c := exec.Command("tmux", append([]string{"-f", "/dev/null"},
		args...)...)
	c.Env, c.Dir = append(h.env, "TMUX="), h.dir
	out, err := c.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// tm is ask, but fails the test where tmux fails.
func (h *host) tm(args ...string) string {
	h.t.Helper()
	out, err := h.ask(args...)
	if err != nil {
		h.t.Fatalf("tmux %s: %v: %s", strings.Join(args, " "), err,
			out)
	}
	return out
}

// open opens a desk with a text, as fr run in the folder does.
func (h *host) open(desk string) {
	h.t.Helper()
	file := filepath.Join(h.t.TempDir(), "desk")
	os.WriteFile(file, []byte(desk), 0o644)
	h.window = strings.TrimSpace(h.fr("", file))
	if !strings.HasPrefix(h.window, "@") {
		h.t.Fatalf("fr: %s", h.window)
	}
}

// fr is what fr's words say, run as a program in pane runs them, or from no
// pane for none: its output, then its error.
func (h *host) fr(pane string, words ...string) string {
	return h.told([]string{"TMUX=" + h.server, "TMUX_PANE=" + pane}, words)
}

// outside is what fr's words say where no tmux is.
func (h *host) outside(words ...string) string {
	return h.told([]string{"TMUX="}, words)
}

func (h *host) told(env, words []string) string {
	c := exec.Command(fr, words...)
	c.Dir, c.Env = h.dir, append(append(h.env, "FR=", "FR_WINDOW="),
		env...)
	out, err := c.CombinedOutput()
	if err != nil {
		return string(out) + err.Error() + NL
	}
	return string(out)
}

// from is what fr's words say as a key or a press says them in the pane of a
// name.
func (h *host) from(name string, words ...string) string {
	return h.fr("", append([]string{words[0], "-t", h.pane(name)},
		words[1:]...)...)
}

// say is what a sentence says, run as fm runs one, or, where it says nothing,
// the last line of why not.
func (h *host) say(sentence string) string {
	c := exec.Command("bash", "-c", sentence)
	c.Dir, c.Env = h.dir, append(h.env, "TMUX="+h.server,
		"TMUX_PANE="+h.pane("fm"), "FR=fm", "card=%fm",
		"FR_WINDOW="+h.window)
	var errs strings.Builder
	c.Stderr = &errs
	out, _ := c.Output()
	if len(out) > 0 || errs.Len() == 0 {
		return string(out)
	}
	why := strings.Split(strings.TrimSpace(errs.String()), NL)
	return why[len(why)-1] + NL
}

// writes has a part of the desk's text be another.
func (h *host) writes(was, is string) {
	h.t.Helper()
	at := filepath.Join(h.home, ".local/state/sys/desk", h.window)
	b, _ := os.ReadFile(at)
	if !strings.Contains(string(b), was) {
		h.t.Fatalf("no %q in\n%s", was, b)
	}
	os.WriteFile(at, []byte(strings.Replace(string(b), was, is, 1)), 0o644)
}

// written is what fr names says once a part of the text is another.
func (h *host) written(was, is string) string {
	h.t.Helper()
	h.writes(was, is)
	return h.from("fm", "names")
}

// panes is what a format says of each pane of the desk, those in sight first,
// or why tmux says nothing of them.
func (h *host) panes(format string) ([]string, error) {
	out, err := h.ask("list-panes", "-s", "-t",
		"=fr-"+strings.Trim(h.window, "@")+":", "-F", format)
	return strings.Split(out, NL), err
}

// pane is that of a name of the desk, by its path, wherever it waits.
func (h *host) pane(path string) string {
	all, _ := h.panes("#{@name} #{pane_id}")
	for _, l := range all {
		if id, ok := strings.CutPrefix(l, path+" "); ok {
			return id
		}
	}
	return ""
}

// keys types keys in a pane.
func (h *host) keys(pane string, keys ...string) {
	h.tm(append([]string{"send-keys", "-t", pane}, keys...)...)
}

// screen is what a pane shows, or why tmux says nothing of it.
func (h *host) screen(pane string) string {
	out, _ := h.ask("capture-pane", "-pJ", "-t", pane)
	return out
}

// prompt waits until the shell of a pane shows its prompt.
func (h *host) prompt(pane string) {
	h.t.Helper()
	if !settle(func() bool {
		return strings.Contains(h.screen(pane), "$")
	}) {
		h.t.Fatalf("the shell shows no prompt: %s", h.screen(pane))
	}
}

// styles are tmux's #[...], which a tag is drawn in.
var styles = regexp.MustCompile(`#\[[^\]]*\]`)

// held is the desk as tmux holds it, a line a pane: a mark, and its name.
// Those in sight come first, as they stand: > has the eye, and * is any other.
// Each has more: its tag, off the border over it; its folder, when it is not
// the desk's; and in quotes what a program said last, or for a shell the
// command that it runs. Those out of sight have -. A desk that is gone holds
// nothing.
func (h *host) held() string {
	shell := filepath.Base(h.tm("show", "-gv", "default-shell"))
	all, err := h.panes(strings.Join([]string{"#{pane_id}", "#{@name}",
		"#{==:#{window_id}," + h.window + "}#{pane_active}",
		"#{window_zoomed_flag}", "#{@tag}", "#{pane_current_path}",
		"#{pane_current_command}", "#{pane_start_command}",
		"#{pane_dead}"}, TAB))
	if err != nil {
		return ""
	}
	held, out := "", []string{}
	for _, l := range all {
		f := strings.Split(l, TAB)
		if f[2] == "00" || f[2] == "01" {
			out = append(out, "- "+f[1]+NL)
			continue
		}
		mark := map[string]string{"10": "* ", "11": "> "}[f[2]]
		held += mark + f[1] + " [" + strings.Join(strings.Fields(
			styles.ReplaceAllString(f[4], "")), " ") + "]"
		if f[2] == "11" && f[3] == "1" {
			held += " zoomed"
		}
		if f[5] != h.dir && f[5] != "" { // as where a program ended
			held += " in " + strings.TrimPrefix(f[5], h.dir+"/")
		}
		switch said := strings.Split(h.screen(f[0]), NL); {
		case !strings.HasSuffix(f[7], `$SHELL"`):
			held += fmt.Sprintf(" %q", said[len(said)-1])
		case f[6] != shell:
			held += " runs " + f[6]
		}
		if f[8] == "1" {
			held += " ended"
		}
		held += NL
	}
	slices.Sort(out)
	return held + strings.Join(out, "")
}
