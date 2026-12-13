package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	. "sys/lib/char"
)

// host is a tmux server of the test's own, and the frame on it.
type host struct {
	t              *testing.T
	home, bin, dir string // bin is first on the path; dir is the frame's
	env            []string
	server         string // as $TMUX names it
	window         string // the frame's
	asked          string // where a stub writes, as stubs has it
}

// hosted starts a tmux server, with no frame yet, its session main 200 by 50,
// and kills it when the test ends. It is on tmux's own socket, but in the
// test's home, so it is also the one that tmux finds with $TMUX unset. fm is a
// stand-in, and env is what the test adds to the environment.
func hosted(t *testing.T, env ...string) *host {
	t.Helper()
	needs(t, "tmux")
	h := &host{t: t, home: t.TempDir(), bin: t.TempDir(), dir: t.TempDir()}
	h.asked = stubs(t, h.bin, "fm=stand")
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

// open lays the frame out, as fr run in the folder does.
func (h *host) open() {
	h.t.Helper()
	file := filepath.Join(h.t.TempDir(), "frame")
	os.WriteFile(file, []byte(frame), 0o644)
	if out := h.fr("", file); out != "" {
		h.t.Fatalf("fr: %s", out)
	}
	h.window = h.tm("show", "-gv", "@fr")
}

// fr is what fr's words say, run as a program in pane runs them, or from no
// pane for none: its output, then its error.
func (h *host) fr(pane string, words ...string) string {
	c := exec.Command(fr, words...)
	c.Dir, c.Env = h.dir, append(h.env, "TMUX="+h.server,
		"TMUX_PANE="+pane, "FR=", "FR_WINDOW=")
	out, err := c.CombinedOutput()
	if err != nil {
		return string(out) + err.Error() + NL
	}
	return string(out)
}

// say is what a sentence says, run as a program in fm's pane runs one, or,
// where it says nothing, the last line of why not.
func (h *host) say(sentence string) string {
	c := exec.Command("bash", "-c", sentence)
	c.Dir, c.Env = h.dir, append(h.env, "TMUX="+h.server,
		"TMUX_PANE="+h.shown("fm"), "FR=fm")
	var errs strings.Builder
	c.Stderr = &errs
	out, _ := c.Output()
	if len(out) > 0 || errs.Len() == 0 {
		return string(out)
	}
	why := strings.Split(strings.TrimSpace(errs.String()), NL)
	return why[len(why)-1] + NL
}

// shown is the pane a slot shows.
func (h *host) shown(slot string) string {
	return h.tm("list-panes", "-t", h.window, "-f",
		"#{==:#{@slot},"+slot+"}", "-F", "#{pane_id}")
}

// tab is the pane of a slot's tab, wherever it waits.
func (h *host) tab(slot, tab string) string {
	return h.tm("list-panes", "-a", "-f", "#{&&:#{==:#{@frame},"+h.window+
		"},#{&&:#{==:#{@slot},"+slot+"},#{==:#{@tab},"+tab+"}}}",
		"-F", "#{pane_id}")
}

// keys types keys in a pane.
func (h *host) keys(pane string, keys ...string) {
	h.tm(append([]string{"send-keys", "-t", pane}, keys...)...)
}

// screen is what a pane shows.
func (h *host) screen(pane string) string {
	return h.tm("capture-pane", "-pJ", "-t", pane)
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

// styles are tmux's #[...], which a tab line is drawn in.
var styles = regexp.MustCompile(`#\[[^\]]*\]`)

// held is the window as tmux holds it: plain, once it is no frame's, and the
// slot with the eye, zoomed where its pane fills the window; then a line a
// slot, by name, and "-" for a pane in none, with its tabs in the order made,
// * on each the window shows. For the last of those it adds the names on the
// border over it; the sides of the window it touches, left and right only
// where the slot shows more than one pane, for the layout across is TestEnd's;
// its folder, when it is not the frame's; and in quotes what a program said
// last, or for a shell the command it runs. A window gone holds nothing, and
// one that changes as it is read gives what tmux says, for the caller to read
// again.
func (h *host) held() string {
	w := h.window
	failed := ""
	tm := func(args ...string) string {
		out, err := h.ask(args...)
		if err != nil && failed == "" {
			failed = out + NL
		}
		return out
	}
	type pane struct {
		n                                    int
		id, win, tab, sides, cwd, cmd, start string
		eye                                  bool
	}
	slots, none := map[string][]pane{}, []pane{}
	eye := "-"
	for _, l := range strings.Split(tm("list-panes", "-a", "-F",
		"#{pane_id}\t#{window_id}\t#{@frame}\t#{@slot}\t#{@tab}\t"+
			"#{?pane_at_top,top ,}#{?pane_at_bottom,bottom ,}"+
			"#{?pane_at_left,left ,}#{?pane_at_right,right ,}\t"+
			"#{pane_current_path}\t#{pane_current_command}\t"+
			"#{pane_start_command}\t"+
			"#{?window_zoomed_flag, zoomed,}\t"+
			"#{pane_active}"), NL) {
		f := strings.Split(l, TAB)
		if len(f) < 11 || f[1] != w && f[2] != w {
			continue
		}
		n, _ := strconv.Atoi(strings.TrimPrefix(f[0], "%"))
		p := pane{n, f[0], f[1], f[4], strings.TrimSpace(f[5]), f[6],
			f[7], f[8], f[1] == w && f[10] == "1"}
		slot := f[3]
		if slot == "" {
			slot, none = "-", append(none, p)
		} else {
			slots[slot] = append(slots[slot], p)
		}
		if p.eye {
			eye = slot + f[9]
		}
	}
	if len(slots)+len(none) == 0 {
		return ""
	}
	out := ""
	if tm("show", "-wqv", "-t", w, "@fr-frame") == "" {
		out = "plain" + NL
	}
	out += "eye: " + eye + NL
	sh := filepath.Base(tm("show", "-gv", "default-shell"))
	line := func(name string, ps []pane) string {
		slices.SortFunc(ps, func(a, b pane) int { return a.n - b.n })
		s, shown, n := name+":", pane{}, 0
		for _, p := range ps {
			mark := " "
			if p.win == w {
				mark, shown, n = " *", p, n+1
			}
			if p.tab != "" {
				s += mark + p.tab
			}
		}
		if shown.id == "" {
			return s + NL
		}
		bar := strings.Fields(styles.ReplaceAllString(tm("display",
			"-p", "-t", shown.id, "#{?#{==:#{pane-border-status},"+
				"top},#{E:pane-border-format},}"), ""))
		if len(bar) > 0 {
			s += " [" + strings.Join(bar, " ") + "]"
		}
		sides := strings.Fields(shown.sides)
		if n == 1 {
			sides = slices.DeleteFunc(sides, func(x string) bool {
				return x == "left" || x == "right"
			})
		}
		s += " " + strings.Join(sides, " ")
		if shown.cwd != h.dir {
			s += " in " + strings.TrimPrefix(shown.cwd, h.dir+"/")
		}
		switch {
		case shown.start != "":
			screen := strings.TrimSpace(tm("capture-pane", "-p",
				"-t", shown.id))
			s += fmt.Sprintf(" %q",
				screen[strings.LastIndex(screen, NL)+1:])
		case shown.cmd != sh:
			s += " runs " + shown.cmd
		}
		return strings.TrimSpace(s) + NL
	}
	names := make([]string, 0, len(slots))
	for name := range slots {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		out += line(name, slots[name])
	}
	slices.SortFunc(none, func(a, b pane) int { return a.n - b.n })
	for _, p := range none {
		out += line("-", []pane{p})
	}
	if failed != "" {
		return failed
	}
	return out
}
