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

// agyInput is agy's hook input: camel case, with the root conversation's id beside the
// conversation's own, and how many times the turn has called the model.
func agyInput(id string, h support.Hook, extra string) string {
	calls := "0"
	if h.Op == "tool" {
		calls = "1"
	}
	in := `{"conversationId":"` + id + `","rootConversationId":"` + id + `","hookEventName":"` + h.Event + `","cwd":"/tmp","invocationNum":` + calls
	if extra != "" {
		in += "," + strings.Replace(extra, `"prompt":`, `"lastUserInput":`, 1)
	}
	return in + "}"
}

// agyContext joins the system messages an agy hook's output adds.
func agyContext(t *testing.T, stdout string) string {
	t.Helper()
	var texts []string
	dec := json.NewDecoder(strings.NewReader(stdout))
	for dec.More() {
		var out struct {
			InjectSteps []struct {
				SystemMessage struct {
					SystemMessage string `json:"systemMessage"`
				} `json:"systemMessage"`
			} `json:"injectSteps"`
		}
		if err := dec.Decode(&out); err != nil {
			t.Fatalf("agy's hook output isn't JSON: %v\n%s", err, stdout)
		}
		for _, s := range out.InjectSteps {
			texts = append(texts, s.SystemMessage.SystemMessage)
		}
	}
	return strings.Join(texts, "\n")
}

// fakeAgySent returns what the fake agy sent to a conversation, in order.
func (e *env) fakeAgySent(id string) []string {
	e.t.Helper()
	raw, err := os.ReadFile(filepath.Join(e.home, "fake-agy-sent.jsonl"))
	if err != nil {
		return nil
	}
	var out []string
	complete := string(raw[:strings.LastIndexByte(string(raw), '\n')+1])
	for line := range strings.Lines(complete) {
		var c map[string]string
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			e.t.Fatalf("fake agy log line %q: %v", line, err)
		}
		if c["thread"] == id {
			out = append(out, c["message"])
		}
	}
	return out
}

// installAgy puts the fake agy on the PATH. Other tests run on a machine without agy.
func (e *env) installAgy() {
	for i, kv := range e.vars {
		if path, ok := strings.CutPrefix(kv, "PATH="); ok {
			e.vars[i] = "PATH=" + filepath.Join(filepath.Dir(fakeBin), "fakeagy") + string(os.PathListSeparator) + path
		}
	}
}

func agyProfile(t *testing.T) support.Profile {
	t.Helper()
	all, err := support.Profiles()
	if err != nil {
		t.Fatal(err)
	}
	return all[slices.IndexFunc(all, func(p support.Profile) bool { return p.Harness == "agy" })]
}

// agy gives the address that wakes a conversation only to the commands its agent runs.
// When the recorded one stops working, as after agy resumes the conversation in a new
// process, a message is never lost: the next turn asks the agent to run one aboard
// command, and from then on messages wake the conversation again.
func TestAgyConversationIsReachedAgainAtItsNewAddress(t *testing.T) {
	t.Parallel()
	p := agyProfile(t)
	e := kitEnv(t, p)
	s := e.kitStart(p, kitID(), "startup", nil)
	kitPair(t, e, s)
	s.idle()
	setAddress := func(address string) {
		for i, kv := range s.vars {
			if strings.HasPrefix(kv, "ANTIGRAVITY_LS_ADDRESS=") {
				s.vars[i] = "ANTIGRAVITY_LS_ADDRESS=" + address
			}
		}
	}
	// Port 1 stands for an agy process that has gone.
	setAddress("localhost:1")
	s.run("status")
	writerSays(t, e, "sent to the old address")
	record := filepath.Join(e.home, "aboard", "state", "agy-endpoints", s.id+".json")
	eventually(t, 15*time.Second, "the address that failed to be dropped", func() bool {
		_, err := os.Stat(record)
		return os.IsNotExist(err)
	})

	setAddress("localhost:4000")
	h, _ := p.Hook("prompt")
	added := kitContext(t, p, h, s.op("prompt", `"prompt":"hello again"`).stdout).text
	if !strings.Contains(added, "Run aboard status once") || !strings.Contains(added, "this session is reviewer on writer-reviewer") {
		t.Fatalf("the turn's start should ask for one aboard command:\n%s", added)
	}
	s.run("status")
	if info, err := os.Stat(record); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the new address should be recorded for the person alone: %v %v", info, err)
	}
	s.idle()
	if !strings.Contains(added, "sent to the old address") {
		if got := s.nextBundle(nil, 15*time.Second); !strings.Contains(got, "sent to the old address") {
			t.Fatalf("the message that waited should wake the conversation:\n%s", got)
		}
	}
	writerSays(t, e, "sent to the new address")
	if got := s.nextBundle(nil, 15*time.Second); !strings.Contains(got, "sent to the new address") {
		t.Fatalf("a message should wake the conversation at its new address:\n%s", got)
	}
	if again := kitContext(t, p, h, s.op("prompt", `"prompt":"and again"`).stdout).text; strings.Contains(again, "Run aboard status once") {
		t.Fatalf("a conversation that can be reached is asked again:\n%s", again)
	}
	token := "fake-agy-token"
	for _, name := range []string{"daemon.log", "delivery.db", "delivery.db-wal"} {
		if raw, err := os.ReadFile(filepath.Join(e.home, "aboard", "state", name)); err == nil && strings.Contains(string(raw), token) {
			t.Errorf("%s holds agy's token", name)
		}
	}
}

// agy sets no variable in its sandbox, so a command that can't connect even to this
// machine says the sandbox is why, at once, and how to run it outside.
func TestAgySandboxIsNamedWithoutAVariable(t *testing.T) {
	t.Parallel()
	p := agyProfile(t)
	e := kitEnv(t, p)
	s := e.kitStart(p, kitID(), "startup", nil)
	kitPair(t, e, s)
	r := e.exec(append(slices.Clone(s.vars), "ABOARD_E2E_DENY_LOOPBACK=1"), "", "daemon", "start", "--json")
	if r.code != 0 {
		t.Fatalf("a running daemon needs no start, in a sandbox or out of it\n%s", r)
	}
	// Another home has no server or daemon that answers, as the sandbox makes it look.
	vars := append(slices.Clone(s.vars), "ABOARD_E2E_DENY_LOOPBACK=1", "ABOARD_HOME="+t.TempDir(), "ABOARD_LOCAL_ADDR=127.0.0.1:1")
	for _, args := range [][]string{{"daemon", "start", "--json"}, {"up", "--json"}} {
		r := e.exec(vars, "", args...)
		if r.code == 0 || !strings.Contains(r.stdout+r.stderr, "sandbox_blocks_network") {
			t.Fatalf("aboard %s in agy's sandbox should name the sandbox\n%s", strings.Join(args, " "), r)
		}
	}
}

// Each of agy's two PreInvocation hooks acts only on its own part of a turn.
func TestAgyHooksSplitATurnsStartFromItsToolBoundaries(t *testing.T) {
	t.Parallel()
	p := agyProfile(t)
	e := kitEnv(t, p)
	s := e.kitStart(p, kitID(), "startup", nil)
	kitPair(t, e, s)
	s.op("prompt", `"invocationNum":2`)
	e.presenceIs("writer-reviewer", "reviewer", "idle", "")
	s.op("prompt", "")
	e.presenceIs("writer-reviewer", "reviewer", "working", "")
	e.postAsOwnerTo("writer-reviewer", "@reviewer", "owner: use the docs")
	if r := s.op("tool", `"invocationNum":0`); r.stdout != "" {
		t.Fatalf("the tool hook acted at a turn's start\n%s", r)
	}
	eventually(t, 10*time.Second, "the owner's message at a tool boundary", func() bool {
		return strings.Contains(s.toolContext(t), "owner: use the docs")
	})
}
