package cli

import (
	"github.com/leonidas1712/aboard/server/internal/delivery"
	"github.com/leonidas1712/aboard/server/internal/delivery/proctable"
	"github.com/leonidas1712/aboard/server/internal/delivery/t3"
)

// inT3 records the T3 Code thread a request's session runs in, so the daemon reaches it
// through T3, and names T3's process as the session's: T3 closes an idle agent and starts
// it again for the next message, so the session lasts as long as T3 does. It never fails
// a command.
func (a *app) inT3(req delivery.Request) delivery.Request {
	if req.Session == "" || req.Harness == "" || req.Harness == "omp" {
		return req
	}
	p, err := a.paths()
	if err != nil {
		return req
	}
	threads := t3.ThreadsIn(p.state)
	th, ok := t3.FromEnv(a.env.Getenv)
	if !ok {
		if req.RuntimeHook {
			threads.Drop(req.Key())
		}
		return req
	}
	server, ok := t3Runs(th.Home)
	if !ok {
		return req
	}
	if th.ID == "" {
		// Codex's hooks aren't told the thread; a command its agent ran recorded it.
		// It stays the thread for as long as the session runs in the same T3.
		have, ok := threads.Get(req.Key())
		if !ok {
			return req
		}
		if have.Home != th.Home {
			threads.Drop(req.Key())
			return req
		}
		th.ID = have.ID
	}
	th.Server = server
	if threads.Put(req.Key(), th) != nil {
		return req
	}
	a.t3Server, req.Process = &server, &server
	return req
}

// t3Runs returns the T3 process when it started the harness this command runs under. A
// harness that an agent in T3 starts has the thread's variables too, but isn't the
// thread's agent, and its messages must not go there.
func t3Runs(home string) (delivery.Process, bool) {
	pid, ok := t3.ServerPID(home)
	if !ok {
		return delivery.Process{}, false
	}
	h, ok := proctable.Harness()
	if !ok {
		return delivery.Process{}, false
	}
	parent, ok := proctable.Parent(h.PID)
	return parent, ok && parent.PID == pid
}
