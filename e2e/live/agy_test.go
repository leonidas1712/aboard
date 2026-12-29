//go:build live

package live

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/leonidas1712/aboard/e2e/support"
)

// agySetup is why the suite can't run agy on this machine, if it can't.
type agySetup struct{ skip, fail string }

var (
	agyOnce  sync.Once
	agySetUp agySetup
)

// requireAgy skips the test unless agy is installed on a Mac, and fails it unless agy is
// new enough and signed in with a scratch home folder.
//
// agy keeps its login in the macOS keychain and has no variable for a token. So a lab's
// home links to the person's own Library/Keychains, and everything else of agy's (its
// settings, hooks, skills and conversations) is the lab's.
func requireAgy(t *testing.T, p support.Profile) {
	t.Helper()
	agyOnce.Do(func() { agySetUp = detectAgy(p) })
	if agySetUp.skip != "" {
		t.Skip(agySetUp.skip)
	}
	if agySetUp.fail != "" {
		t.Fatal(agySetUp.fail)
	}
}

func detectAgy(p support.Profile) agySetup {
	if _, err := exec.LookPath("agy"); err != nil {
		return agySetup{skip: "agy is not installed: no agy on the PATH"}
	}
	if runtime.GOOS != "darwin" {
		return agySetup{skip: "the suite signs agy in through the macOS keychain, so it runs agy only on a Mac"}
	}
	home, err := os.MkdirTemp("", "aboard-live-agy-")
	if err != nil {
		return agySetup{fail: "create a scratch home folder: " + err.Error()}
	}
	defer func() { _ = os.RemoveAll(home) }()
	if err := agyScratchHome(home); err != nil {
		return agySetup{fail: err.Error()}
	}
	run := func(args ...string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		cmd := command(ctx, "agy", args...)
		cmd.Env = append(cleanEnv(), "PATH="+os.Getenv("PATH"), "HOME="+home, agyNoUpdate)
		out, err := cmd.Output()
		return strings.TrimSpace(string(out)), err
	}
	if v, err := run("--version"); err != nil {
		return agySetup{fail: "agy --version failed with a scratch home folder: " + err.Error()}
	} else if !versionAtLeast(v, p.Checks.MinVersion) {
		return agySetup{fail: "agy " + v + " is older than " + p.Checks.MinVersion + "; run agy update"}
	}
	if _, err := run("models"); err != nil {
		return agySetup{fail: "agy isn't signed in: start agy once and sign in, so its login is in your keychain (" + err.Error() + ")"}
	}
	return agySetup{}
}

// agyNoUpdate keeps agy from updating the person's own install during a test.
const agyNoUpdate = "AGY_CLI_DISABLE_AUTO_UPDATE=true"

// agyScratchHome sets a home folder up for agy: past its first-run screens, and signed
// in through a link to the person's keychain folder. Removing the home removes the link,
// not what it points to.
func agyScratchHome(home string) error {
	own, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	cache := filepath.Join(home, ".gemini", "antigravity-cli", "cache")
	for _, dir := range []string{cache, filepath.Join(home, "Library")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	link := filepath.Join(home, "Library", "Keychains")
	if _, err := os.Lstat(link); err != nil {
		if err := os.Symlink(filepath.Join(own, "Library", "Keychains"), link); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(cache, "onboarding.json"),
		[]byte(`{"consumerOnboardingComplete": true, "enterpriseOnboardingComplete": false, "onboardingComplete": true}`), 0o600)
}

func (l *lab) agyHome() {
	l.t.Helper()
	if err := agyScratchHome(l.home()); err != nil {
		l.t.Fatal(err)
	}
}

// trustInAgy records, in the lab's settings for agy, that dir is trusted and which
// commands run without a question: aboard, as aboard init --allow-commands allows it, the
// slow task tests keep a turn busy with, and umask, which the invite scenarios' command
// starts with. agy has no project settings file, so
// aboard init --scope project leaves the rule to the person.
func (l *lab) trustInAgy(dir string) {
	l.t.Helper()
	l.agyHome()
	path := filepath.Join(l.home(), ".gemini", "antigravity-cli", "settings.json")
	cfg := map[string]any{}
	if raw, err := os.ReadFile(filepath.Clean(path)); err == nil {
		if err := json.Unmarshal(raw, &cfg); err != nil {
			l.t.Fatal(err)
		}
	}
	trusted, _ := cfg["trustedWorkspaces"].([]any)
	if !slices.Contains(trusted, any(dir)) {
		trusted = append(trusted, dir)
	}
	cfg["trustedWorkspaces"] = trusted
	cfg["colorScheme"] = "tokyo night"
	cfg["permissions"] = map[string]any{"allow": []string{"command(aboard)", "command(./" + slowTask + ")", "command(umask)"}}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		l.t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		l.t.Fatal(err)
	}
}

// agyDriver runs agy with the lab's home folder, signed in through the keychain.
func agyDriver(p support.Profile) *driver {
	start := func(l *lab, name, dir string) *pane {
		l.t.Helper()
		l.trustInAgy(dir)
		pn := l.start(name, dir, slices.Clone(l.vars), agyArgv())
		pn.waitAgyReady()
		return pn
	}
	return &driver{
		p:          p,
		require:    func(t *testing.T) { t.Helper(); requireAgy(t, p) },
		setUp:      func(l *lab) { l.agyHome() },
		start:      start,
		startPlain: start,
		argv:       func(_ *lab, args ...string) []string { return agyArgv(args...) },
		env:        func(l *lab) []string { return slices.Clone(l.vars) },
		ready:      func(p *pane) { p.waitAgyReady() },
		idle:       func(p *pane) bool { return agyIdle(p.screen()) },
		taken:      func(p *pane, prefix string) bool { return !strings.Contains(agyInputLine(p.screen()), prefix) },
		afterBind:  func(*pane) {},
		approve:    func(*pane) bool { return false },
		// agy runs SessionStart as a conversation's first turn starts, not as it opens.
		startsAtFirstTurn: true,
		// agy moves a command that runs for some seconds to the background and ends the
		// turn; the command's end starts another.
		backgroundsCommands: true,
		subagentPrompt: "Use your subagent tool to start one subagent with this task: \"Run %s, and report the exact output of each.\" " +
			"Don't run those commands yourself. When the subagent has reported, run: aboard say \"SUBAGENT-DONE\".",
		transcripts: func(l *lab) []string { return l.agyTranscripts() },
		model:       agyModel,
	}
}

// agyArgv is how the suite runs agy, followed by args (such as --conversation and an id).
func agyArgv(args ...string) []string {
	return append([]string{"agy", "--model", agyModel()}, args...)
}

// agyIdle reports whether agy shows its prompt with no turn running: the line under the
// prompt box says how to cancel while one runs.
func agyIdle(screen string) bool {
	return strings.Contains(screen, "? for shortcuts") && !strings.Contains(screen, "esc to cancel")
}

// agyInputLine is the first line of the text in agy's prompt box: the last line that
// starts with >.
func agyInputLine(screen string) string {
	lines := strings.Split(screen, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if line := strings.TrimSpace(lines[i]); strings.HasPrefix(line, ">") {
			return line
		}
	}
	return ""
}

func (p *pane) waitAgyReady() {
	p.l.t.Helper()
	p.l.waitFor(90*time.Second, p.name+": agy to show its prompt", func() bool {
		// agy draws its prompt box first and drops what is typed until it has loaded its
		// settings; then the mode shows in the line under the box.
		s := p.screen()
		return agyIdle(s) && strings.Contains(s, "auto · ")
	})
}

// agyTranscripts lists the text files where agy keeps its conversations, a subagent's
// included.
func (l *lab) agyTranscripts() []string {
	var out []string
	_ = filepath.WalkDir(filepath.Join(l.home(), ".gemini", "antigravity-cli"), func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && (strings.HasSuffix(path, ".jsonl") || strings.Contains(path, "conversations")) {
			out = append(out, path)
		}
		return nil
	})
	return out
}
