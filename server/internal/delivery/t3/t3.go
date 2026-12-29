// Package t3 delivers to agents that run inside T3 Code, an app that starts harnesses
// itself and closes an idle one after a few minutes. A harness's own way in isn't there
// to use then, so bundles go through T3's command, `t3 thread send`, which starts the
// agent again when it has to. Aboard commands run in a thread record which one it is.
package t3

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/leonidas1712/aboard/server/internal/delivery"
)

// The variables T3 gives the harnesses it starts. Codex's hooks have all but the thread,
// and HomeEnv is there only when a person chose T3's data folder.
const (
	ThreadEnv  = "T3CODE_THREAD_ID"
	HomeEnv    = "T3CODE_HOME"
	CommandEnv = "T3CODE_CLI_PATH"
)

// Thread is a T3 thread and how to reach the T3 that runs it. It holds no credential.
type Thread struct {
	ID   string `json:"id"`
	Home string `json:"home"`
	// Server is the T3 process.
	Server delivery.Process `json:"server"`
}

// FromEnv returns the thread a command runs in, without its Server. ok is false outside
// T3; ID is empty where T3 doesn't say which thread it is.
func FromEnv(getenv func(string) string) (th Thread, ok bool) {
	th = Thread{ID: getenv(ThreadEnv), Home: getenv(HomeEnv)}
	if home := getenv("HOME"); th.Home == "" && home != "" && (th.ID != "" || getenv(CommandEnv) != "") {
		th.Home = filepath.Join(home, ".t3") // T3's default
	}
	return th, filepath.IsAbs(th.Home) && (th.ID == "" || threadID.MatchString(th.ID))
}

// ServerPID returns the process id of the T3 that uses a data folder.
func ServerPID(home string) (int, bool) {
	raw, err := os.ReadFile(filepath.Join(filepath.Clean(home), "userdata", "server-runtime.json"))
	var runtime struct {
		PID int `json:"pid"`
	}
	if err != nil || json.Unmarshal(raw, &runtime) != nil || runtime.PID <= 1 {
		return 0, false
	}
	return runtime.PID, true
}

// threadID starts with a letter or digit, so an id is never read as a flag.
var (
	threadID  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9:%._-]{0,255}$`)
	sessionID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,127}$`)
)

// Threads records the thread of each session that runs in T3, one file each.
type Threads struct{ dir string }

// ThreadsIn returns the threads recorded under a state folder.
func ThreadsIn(state string) Threads { return Threads{dir: filepath.Join(state, "t3-threads")} }

func (t Threads) path(key delivery.SessionKey) (string, bool) {
	return filepath.Join(t.dir, key.Harness+"-"+key.ID+".json"),
		t.dir != "" && sessionID.MatchString(key.Harness) && sessionID.MatchString(key.ID)
}

// Get returns a session's thread.
func (t Threads) Get(key delivery.SessionKey) (Thread, bool) {
	path, ok := t.path(key)
	if !ok {
		return Thread{}, false
	}
	var th Thread
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil || json.Unmarshal(raw, &th) != nil || !threadID.MatchString(th.ID) || !filepath.IsAbs(th.Home) {
		return Thread{}, false
	}
	return th, true
}

// Put records a session's thread.
func (t Threads) Put(key delivery.SessionKey, th Thread) error {
	path, ok := t.path(key)
	if !ok {
		return fmt.Errorf("%s can't name a T3 thread's file", key)
	}
	if have, ok := t.Get(key); ok && have == th {
		return nil
	}
	if err := os.MkdirAll(t.dir, 0o700); err != nil {
		return fmt.Errorf("create the folder for T3 threads: %w", err)
	}
	raw, err := json.Marshal(th)
	if err != nil {
		return fmt.Errorf("encode the T3 thread: %w", err)
	}
	tmp, err := os.CreateTemp(t.dir, ".new-*")
	if err != nil {
		return fmt.Errorf("record the T3 thread: %w", err)
	}
	_, werr := tmp.Write(raw)
	if err := errors.Join(werr, tmp.Close()); err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("record the T3 thread: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("record the T3 thread: %w", err)
	}
	return nil
}

// Drop forgets a session's thread: the session runs outside T3 now.
func (t Threads) Drop(key delivery.SessionKey) {
	if path, ok := t.path(key); ok {
		_ = os.Remove(path)
	}
}

// Hosts gives the daemon an adapter for each session that runs in T3.
type Hosts struct {
	Threads Threads
	Alive   func(delivery.Process) bool

	mu sync.Mutex
	// asked is when T3 last couldn't take a message for a thread, so a session that
	// stays busy doesn't run its command several times a second.
	asked map[string]time.Time
}

var _ delivery.Hosts = (*Hosts)(nil)

// Host returns the adapter for a session that runs in T3.
func (h *Hosts) Host(key delivery.SessionKey) (delivery.Adapter, bool) {
	if _, ok := h.Threads.Get(key); !ok {
		return nil, false
	}
	return adapter{hosts: h, key: key}, true
}

type adapter struct {
	hosts *Hosts
	key   delivery.SessionKey
}

func (a adapter) Harness() string                      { return a.key.Harness }
func (adapter) Validate(context.Context, string) error { return nil }

// WaitsForIdle is false: no hook waits, and T3 starts the turn.
func (adapter) WaitsForIdle() bool { return false }

// busyPause is how long a thread that couldn't take a message is left alone.
const busyPause = 5 * time.Second

// Hand sends the bundle to the thread, and T3's acceptance confirms it. T3 takes a message
// as the answer to a question the agent has open, so a thread that has one, or whose turn
// could still open one, is busy.
func (a adapter) Hand(ctx context.Context, h delivery.Handover) (bool, error) {
	th, ok := a.hosts.Threads.Get(a.key)
	if !ok || !a.hosts.Alive(th.Server) {
		return false, fmt.Errorf("%w: T3 Code isn't running the thread", delivery.ErrBusy)
	}
	if a.hosts.paused(th.ID) {
		return false, fmt.Errorf("%w: the T3 thread couldn't take a message just now", delivery.ErrBusy)
	}
	confirmed, err := send(ctx, th, h.Bundle)
	if errors.Is(err, delivery.ErrBusy) {
		a.hosts.pause(th.ID)
	}
	return confirmed, err
}

func (h *Hosts) paused(id string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return time.Since(h.asked[id]) < busyPause
}

func (h *Hosts) pause(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.asked == nil {
		h.asked = map[string]time.Time{}
	}
	h.asked[id] = time.Now()
}

func send(ctx context.Context, th Thread, bundle string) (bool, error) {
	var shown struct {
		Thread struct {
			ID      string `json:"threadId"`
			Pending *int   `json:"pendingRequestCount"`
			Run     string `json:"activeRunId"`
		} `json:"thread"`
	}
	if err := run(ctx, th, "", &shown, "show", th.ID, "--messages", "1"); err != nil {
		return false, err
	}
	switch {
	case shown.Thread.ID != th.ID || shown.Thread.Pending == nil:
		return false, errors.New("t3 thread show: the answer doesn't describe the thread")
	case *shown.Thread.Pending > 0:
		return false, fmt.Errorf("%w: the agent waits for its person's answer", delivery.ErrBusy)
	case shown.Thread.Run != "":
		// A running agent could ask something before the message is sent.
		return false, fmt.Errorf("%w: a turn is running in the T3 thread", delivery.ErrBusy)
	}
	var sent struct {
		ID string `json:"threadId"`
	}
	if err := run(ctx, th, bundle, &sent, "send", th.ID, "-"); err != nil {
		return false, err
	}
	if sent.ID != th.ID {
		return false, errors.New("t3 thread send: the answer doesn't say the thread took it")
	}
	return true, nil
}

// command is the person's installed t3: where T3 puts it, else on the daemon's PATH. The
// path T3 gives its agents isn't used, since any command could set that variable to have
// the daemon run something else.
func command() (string, error) {
	if home, err := os.UserHomeDir(); err == nil {
		cli := filepath.Join(home, ".t3", "bin", "t3")
		if info, err := os.Stat(cli); err == nil && info.Mode().IsRegular() {
			return cli, nil
		}
	}
	cli, err := exec.LookPath("t3")
	if err != nil {
		return "", fmt.Errorf("find T3 Code's t3 command: %w", err)
	}
	return cli, nil
}

// run runs one `t3 thread` command, with the message on its standard input, never in its
// arguments. T3's error text can quote its input, so it is only matched, never reported.
func run(ctx context.Context, th Thread, stdin string, out any, args ...string) error {
	what := "t3 thread " + args[0]
	cli, err := command()
	if err != nil {
		return err
	}
	args = append(append([]string{"thread"}, args...), "--json", "--base-dir", th.Home)
	cmd := exec.CommandContext(ctx, cli, args...) //nolint:gosec // the person's own t3
	cmd.Stdin = strings.NewReader(stdin)
	cmd.WaitDelay = 2 * time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	text := stdout.String() + stderr.String()
	switch {
	case ctx.Err() != nil:
		return fmt.Errorf("%s: %w", what, ctx.Err())
	case err == nil:
		if json.Unmarshal(stdout.Bytes(), out) != nil {
			return fmt.Errorf("%s: the answer isn't JSON", what)
		}
		return nil
	case strings.Contains(text, "No running T3 Code server"):
		return fmt.Errorf("%w: T3 Code isn't running", delivery.ErrBusy)
	case strings.Contains(text, "thread was not found"):
		return fmt.Errorf("%w: T3 Code has no such thread", delivery.ErrTargetAbsent)
	default:
		return fmt.Errorf("%s: %w", what, err)
	}
}
