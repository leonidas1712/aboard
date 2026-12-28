//go:build e2e

package e2e

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/leonidas1712/aboard/e2e/support"
)

// t3Thread puts a session inside a T3 Code thread: the variables T3 sets, a t3 command
// that keeps what it is sent, and a data folder that names server as T3's process. The
// harness here is this test's process, so its parent stands for T3.
func t3Thread(t *testing.T, e *env, server int) (vars []string, sent func() string) {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(e.home, ".t3", "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "userdata"), 0o700); err != nil {
		t.Fatal(err)
	}
	runtime, err := json.Marshal(map[string]int{"pid": server})
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "sent")
	for path, text := range map[string]string{
		filepath.Join(dir, "userdata", "server-runtime.json"): string(runtime),
		filepath.Join(bin, "t3"): `#!/bin/sh
if [ "$2" = show ]; then echo "{\"thread\":{\"threadId\":\"$3\",\"pendingRequestCount\":0}}"
else cat >> ` + log + `; echo "{\"threadId\":\"$3\"}"; fi
`,
	} {
		if err := os.WriteFile(path, []byte(text), 0o700); err != nil { //nolint:gosec // a test program
			t.Fatal(err)
		}
	}
	vars = []string{"T3CODE_THREAD_ID=mcp:thread", "T3CODE_HOME=" + dir}
	return vars, func() string {
		raw, _ := os.ReadFile(filepath.Clean(log))
		return string(raw)
	}
}

func kitProfile(t *testing.T, harness string) support.Profile {
	t.Helper()
	all, err := support.Profiles()
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(all, func(p support.Profile) bool { return p.Harness == harness })
	if i < 0 {
		t.Fatalf("no profile for %s", harness)
	}
	return all[i]
}

// An agent T3 has closed as idle still gets its messages: T3 starts it again for them.
func TestMessagesReachAnAgentT3Closed(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"claude-code", "codex"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := kitProfile(t, name)
			e := kitEnv(t, p)
			vars, sent := t3Thread(t, e, os.Getppid())
			s := e.kitStart(p, kitID(), "startup", vars)
			kitPair(t, e, s)
			if name == "claude-code" {
				s.op("end", `"reason":"other"`)
			}
			e.presenceIs("writer-reviewer", "reviewer", "idle", "")
			e.postAsOwnerTo("writer-reviewer", "@reviewer", "owner: use the docs")
			eventually(t, 15*time.Second, "the message goes through T3", func() bool {
				return strings.Contains(sent(), "owner: use the docs")
			})
		})
	}
}

// A harness that an agent in T3 starts has the thread's variables too, but its messages
// must not go to the thread.
func TestAnAgentStartedInsideAThreadIsNotTheThread(t *testing.T) {
	t.Parallel()
	p := kitProfile(t, "claude-code")
	e := kitEnv(t, p)
	vars, _ := t3Thread(t, e, os.Getpid())
	s := e.kitStart(p, kitID(), "startup", vars)
	kitPair(t, e, s)
	// T3 closing its own agent leaves the session open; this one just ends.
	s.op("end", `"reason":"other"`)
	e.presenceIs("writer-reviewer", "reviewer", "no_session", "")
}
