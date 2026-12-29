//go:build e2e

package e2e

import (
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"testing"
)

func TestSetupInheritedSandboxMarkersReuseTheSavedAccount(t *testing.T) {
	t.Parallel()
	tm := newTeam(t)
	board := tm.newBoard(tm.admin, "private")
	for _, jsonOutput := range []bool{false, true} {
		invite := tm.admin.run("invite", "--person", "--board", board, "--json").json(t)
		link := field(t, invite, "link").(string)
		if !strings.Contains(field(t, invite, "prompt").(string), "Run Aboard outside your agent's sandbox; approve it when your harness asks.") {
			t.Fatal("invite omitted sandbox approval guidance")
		}
		person := newPersonHome(t, "maya")
		handle := "maya-text"
		if jsonOutput {
			handle = "maya-json"
		}
		args := []string{"setup", link, "--handle", handle}
		if jsonOutput {
			args = append(args, "--json")
		}
		const sessionID = "019a0000-0000-7000-8000-000000000061"
		markers := []string{"CODEX_SANDBOX=seatbelt", "CODEX_SANDBOX_NETWORK_DISABLED=1"}
		started := person.exec(markers, "", "daemon", "start", "--json")
		if started.code != 0 {
			t.Fatalf("inherited markers blocked reachable daemon startup: %s", started)
		}
		session := person.codexSession(sessionID)
		session.vars = append(session.vars, markers...)
		configured := session.run(args...)
		if !strings.Contains(configured.stdout, "reply to it on the board") {
			t.Fatalf("setup omitted welcome reply guidance: %s", configured)
		}
		key := tm.key(person)
		command := "aboard setup --continue --handle " + handle
		resumed := session.run(append(strings.Fields(command)[1:], "--json")...).json(t)
		if field(t, resumed, "steps.1.state") != "complete" || field(t, resumed, "steps.2.state") != "complete" || field(t, resumed, "steps.4.state") != "complete" || tm.key(person) != key {
			t.Fatalf("continuation lost account or membership: %v", resumed)
		}
	}
}

func TestSetupNetworkSandboxKeepsAnUncertainContinuation(t *testing.T) {
	t.Parallel()
	tm := newTeam(t)
	invite := tm.admin.run("invite", "--person", "--json").json(t)
	person := newPersonHome(t, "maya")
	link := field(t, invite, "link").(string)
	target, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(&url.URL{Scheme: target.Scheme, Host: target.Host})
	front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/connect" {
			conn, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				_ = conn.Close()
			}
			return
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(front.Close)
	link = front.URL + "/join#" + target.Fragment
	refused := person.exec([]string{"CODEX_THREAD_ID=019a0000-0000-7000-8000-000000000062", "CODEX_SANDBOX=seatbelt", "CODEX_SANDBOX_NETWORK_DISABLED=1"}, "", "setup", link, "--handle", "maya", "--json")
	if refused.code != 1 {
		t.Fatalf("network sandbox should refuse setup: %s", refused)
	}
	value := refused.json(t)
	if field(t, value, "state") != "uncertain" || field(t, value, "next.command") != "aboard setup --continue --handle maya" {
		t.Fatalf("uncertain setup lost continuation: %s", refused)
	}
}

// An attempt the sandbox is known to stop never uses the invite, so the same command
// finishes setup once it runs outside.
func TestSetupBlockedByTheSandboxFinishesOutsideIt(t *testing.T) {
	t.Parallel()
	tm := newTeam(t)
	for name, session := range map[string][]string{
		"codex": {"CODEX_THREAD_ID=019a0000-0000-7000-8000-000000000063", "CODEX_SANDBOX=seatbelt", "CODEX_SANDBOX_NETWORK_DISABLED=1"},
		"agy":   {"ANTIGRAVITY_CONVERSATION_ID=019a0000-0000-7000-8000-000000000064"},
	} {
		link := field(t, tm.admin.run("invite", "--person", "--json").json(t), "link").(string)
		person := newPersonHome(t, "maya")
		args := []string{"setup", link, "--handle", "maya-" + name, "--json"}
		blocked := person.exec(append([]string{"ABOARD_E2E_DENY_LOOPBACK=1"}, session...), "", args...)
		if blocked.code == 0 || !strings.Contains(blocked.stdout+blocked.stderr, "sandbox_blocks_network") ||
			!strings.Contains(blocked.stdout+blocked.stderr, "aboard setup --continue --handle maya-"+name) ||
			!strings.Contains(blocked.stdout+blocked.stderr, "aboard init --harness "+name+" --allow-commands") {
			t.Fatalf("%s: setup in the sandbox should name it and how to continue: %s", name, blocked)
		}
		outside := person.exec(session, "", "setup", "--continue", "--handle", "maya-"+name, "--json")
		if field(t, outside.json(t), "steps.1.state") != "complete" {
			t.Fatalf("%s: setup outside the sandbox should create the account: %s", name, outside)
		}
		if !strings.Contains(outside.stdout, "allowed aboard commands to run outside its sandbox") {
			t.Fatalf("%s: setup should let aboard commands run outside the sandbox: %s", name, outside)
		}
	}
}

// agy and Codex hand their hooks no boot id. Once a hook has run in the session, setup
// knows the hooks work and finishes, rather than asking for a restart again.
func TestSetupFinishesOnceTheSessionsHooksRun(t *testing.T) {
	t.Parallel()
	tm := newTeam(t)
	board := tm.newBoard(tm.admin, "private")
	for _, name := range []string{"agy", "codex"} {
		p := kitProfile(t, name)
		link := field(t, tm.admin.run("invite", "--person", "--board", board, "--json").json(t), "link").(string)
		person := newPersonHome(t, "maya")
		id := kitID()
		vars := append([]string{p.Identity.Env + "=" + id}, kitFakes[name].env...)
		if p.Identity.RootEnv != "" {
			vars = append(vars, p.Identity.RootEnv+"="+id)
		}
		s := &kitSession{session: &session{e: person, harness: name, id: id, vars: vars}, p: p}
		first := s.run("setup", link, "--handle", "maya-"+name, "--json")
		if v := first.json(t); field(t, v, "steps.3.state") == "complete" || !strings.Contains(field(t, v, "next.resume").(string), "estart") {
			t.Fatalf("%s: new hooks should need a restart\n%s", name, first)
		}
		if r := s.op("prompt", ""); r.code != 0 {
			t.Fatalf("%s: the hook failed\n%s", name, r)
		}
		done := s.run("setup", "--continue", "--handle", "maya-"+name, "--json")
		if v := done.json(t); field(t, v, "steps.3.state") != "complete" || strings.Contains(field(t, v, "next.resume").(string), "estart") {
			t.Fatalf("%s: setup should finish once the hooks have run\n%s", name, done)
		}
	}
}
