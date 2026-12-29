package t3_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leonidas1712/aboard/server/internal/delivery"
	"github.com/leonidas1712/aboard/server/internal/delivery/t3"
)

var key = delivery.SessionKey{Harness: "claude-code", ID: "019a0000-0000-7000-8000-000000000001"}

// fakeT3 is a t3 command that answers show and send with the given shell lines, and
// keeps what it was sent.
func fakeT3(t *testing.T, show, send string) (sent string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	if err := os.MkdirAll(filepath.Join(dir, ".t3", "bin"), 0o700); err != nil {
		t.Fatal(err)
	}
	sent = filepath.Join(dir, "sent")
	script := "#!/bin/sh\nif [ \"$2\" = show ]; then " + show + "\nelse cat > " + sent + "; echo \"$@\" > " + sent + ".args; " + send + "\nfi\n"
	if err := os.WriteFile(filepath.Join(dir, ".t3", "bin", "t3"), []byte(script), 0o700); err != nil { //nolint:gosec // a test program
		t.Fatal(err)
	}
	return sent
}

func hand(t *testing.T, alive bool) (hosts *t3.Hosts, deliver func() (bool, error)) {
	t.Helper()
	threads := t3.ThreadsIn(t.TempDir())
	if err := threads.Put(key, t3.Thread{ID: "mcp:one", Home: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	hosts = &t3.Hosts{Threads: threads, Alive: func(delivery.Process) bool { return alive }}
	return hosts, func() (bool, error) {
		ad, ok := hosts.Host(key)
		if !ok {
			t.Fatal("the session has a thread, so T3 hosts it")
		}
		return ad.Hand(context.Background(), delivery.Handover{SessionID: key.ID, Bundle: "SECRET bundle"})
	}
}

const (
	free = `echo '{"thread":{"threadId":"mcp:one","pendingRequestCount":0}}'`
	took = `echo '{"threadId":"mcp:one","delivery":"queued"}'`
)

func TestHandSendsTheBundleOnStandardInput(t *testing.T) {
	sent := fakeT3(t, free, took)
	_, h := hand(t, true)
	if confirmed, err := h(); !confirmed || err != nil {
		t.Fatalf("Hand = %v, %v", confirmed, err)
	}
	body, _ := os.ReadFile(filepath.Clean(sent))
	args, _ := os.ReadFile(filepath.Clean(sent + ".args"))
	if string(body) != "SECRET bundle" || strings.Contains(string(args), "SECRET") {
		t.Fatalf("sent %q with arguments %q", body, args)
	}
}

// T3 takes a message for a thread that asked its person something as the answer, so an
// agent's message waits until the person has answered, and while a turn could still ask.
func TestAMessageNeverAnswersAQuestion(t *testing.T) {
	for name, thread := range map[string]string{
		"a question is open": `"pendingRequestCount":1,"activeRunId":"run:1"`,
		"a turn runs":        `"pendingRequestCount":0,"activeRunId":"run:1"`,
	} {
		t.Run(name, func(t *testing.T) {
			sent := fakeT3(t, `echo '{"thread":{"threadId":"mcp:one",`+thread+`}}'`, took)
			_, h := hand(t, true)
			for range 2 {
				if confirmed, err := h(); confirmed || !errors.Is(err, delivery.ErrBusy) {
					t.Fatalf("Hand = %v, %v; want ErrBusy", confirmed, err)
				}
			}
			if _, err := os.Stat(sent); err == nil {
				t.Fatal("the message was sent")
			}
		})
	}
}

func TestHandReadsT3sErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		show, send string
		alive      bool
		want       error
	}{
		"T3 has quit":             {free, took, false, delivery.ErrBusy},
		"T3 isn't running":        {`echo "No running T3 Code server uses it." >&2; exit 1`, took, true, delivery.ErrBusy},
		"the thread was deleted":  {`echo "The thread was not found." >&2; exit 1`, took, true, delivery.ErrTargetAbsent},
		"another error":           {free, `echo "SECRET" >&2; exit 1`, true, nil},
		"an answer for another":   {free, `echo '{"threadId":"mcp:two"}'`, true, nil},
		"no count of questions":   {`echo '{"thread":{"threadId":"mcp:one"}}'`, took, true, nil},
		"an answer that is empty": {free, `echo '{}'`, true, nil},
	} {
		t.Run(name, func(t *testing.T) {
			fakeT3(t, tc.show, tc.send)
			_, h := hand(t, tc.alive)
			confirmed, err := h()
			if confirmed || err == nil || tc.want != nil && !errors.Is(err, tc.want) || strings.Contains(err.Error(), "SECRET") {
				t.Fatalf("Hand = %v, %v; want %v", confirmed, err, tc.want)
			}
		})
	}
}

func TestASessionThatLeftT3IsNotHosted(t *testing.T) {
	hosts, _ := hand(t, true)
	hosts.Threads.Drop(key)
	if _, ok := hosts.Host(key); ok {
		t.Fatal("T3 still hosts a session that left it")
	}
}

func TestOnlyAUsableThreadIsTaken(t *testing.T) {
	env := map[string]string{t3.ThreadEnv: "mcp:one", t3.HomeEnv: "/x"}
	with := func(k, v string) func(string) string {
		return func(name string) string {
			if name == k {
				return v
			}
			return env[name]
		}
	}
	if _, ok := t3.FromEnv(with("", "")); !ok {
		t.Fatal("a T3 thread's variables weren't taken")
	}
	for k, v := range map[string]string{t3.ThreadEnv: "--base-dir", t3.HomeEnv: "x"} {
		if _, ok := t3.FromEnv(with(k, v)); ok {
			t.Errorf("took %s=%q", k, v)
		}
	}
}

// The desktop app names its data folder only when a person chose one.
func TestT3sDefaultFolderIsUsed(t *testing.T) {
	for name, c := range map[string]struct {
		env  map[string]string
		home string
	}{
		"a thread":            {map[string]string{"HOME": "/u", t3.ThreadEnv: "one"}, "/u/.t3"},
		"Codex's hooks":       {map[string]string{"HOME": "/u", t3.CommandEnv: "/u/.t3/bin/t3"}, "/u/.t3"},
		"a folder they chose": {map[string]string{"HOME": "/u", t3.ThreadEnv: "one", t3.HomeEnv: "/x"}, "/x"},
		"outside T3":          {map[string]string{"HOME": "/u"}, ""},
	} {
		th, ok := t3.FromEnv(func(k string) string { return c.env[k] })
		if ok != (c.home != "") || th.Home != c.home {
			t.Errorf("%s: %+v %v", name, th, ok)
		}
	}
}
