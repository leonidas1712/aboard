package cli

import (
	"context"
	"time"
)

// sandboxed reports the harness whose sandbox this command runs in, if any, from the
// variables its profile lists. A daemon started there would inherit the sandbox and
// couldn't reach the harness.
func (a *app) sandboxed() (harness, fix string, ok bool) {
	if harness, fix, ok = a.registry().Sandboxed(a.henv()); ok {
		return harness, fix, true
	}
	harness, ok = a.sandboxProbed()
	return harness, "", ok
}

// networkBlocked reports the harness whose sandbox this command runs in when that
// sandbox blocks network access, as Codex's does by default: then neither the server's
// address nor the daemon's socket can be reached from there, running or not.
func (a *app) networkBlocked() (harness string, ok bool) {
	if harness, ok = a.registry().NetworkBlocked(a.henv()); ok {
		return harness, true
	}
	return a.sandboxProbed()
}

// sandboxProbed reports the harness whose session this command runs in when that harness
// marks its sandbox with no variable and this process can't even connect to itself.
//
//nolint:contextcheck // a quick local check with its own time limit, run once per command
func (a *app) sandboxProbed() (harness string, ok bool) {
	if a.probedSandbox == nil {
		name := ""
		if key, ok := a.registry().RootSession(a.henv()); ok {
			if h, ok := a.registry().Get(key.Harness); ok && h.Profile().SandboxProbe {
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				if sandboxNetworkProbe(ctx, a.env.Getenv) != nil {
					name = h.Profile().Name
				}
			}
		}
		a.probedSandbox = &name
	}
	return *a.probedSandbox, *a.probedSandbox != ""
}

// allowFix is how to let a harness run aboard commands outside its sandbox.
const allowFix = "aboard init --yes --allow-commands"

// sandboxBlocksNetwork is the error for a command that got no answer from the server
// or the daemon inside a sandbox that blocks network access. Whether they run can't be
// told from there, so it names the sandbox rather than saying they stopped.
func sandboxBlocksNetwork(harness, what string) *Error {
	return &Error{
		Code: "sandbox_blocks_network",
		Message: "This command runs inside " + harness + "'s sandbox, which blocks network access, so it can't reach " +
			what + ".",
		Hint: "Run " + allowFix + " in a terminal, which lets " + harness + " run aboard commands outside its sandbox, " +
			"or approve running this command outside the sandbox. Then run it again.",
	}
}

// daemonInSandbox is the error for a command that would have to start the delivery
// daemon inside a harness's sandbox.
func daemonInSandbox(harness, fix string) *Error {
	return &Error{
		Code: "daemon_in_sandbox",
		Message: "The delivery daemon isn't running, and this command runs inside " + harness +
			"'s sandbox, where a daemon couldn't reach " + harness + ".",
		Hint: "Either " + fix + ", so its session-start hook starts the daemon outside the sandbox, " +
			"or run aboard daemon start in a normal terminal. Then run this command again.",
	}
}

// sandboxDaemonError is the error for a sandboxed command that found no daemon, or nil
// outside a sandbox: the sandbox may hide a running daemon, or none runs and it mustn't
// start there.
func (a *app) sandboxDaemonError(ctx context.Context) *Error {
	harness, fix, sandboxed := a.sandboxed()
	if !sandboxed {
		return nil
	}
	// Escalated commands can retain sandbox markers. Check the current process's
	// ability to listen and connect before preventing daemon startup.
	err := sandboxNetworkProbe(ctx, a.env.Getenv)
	if err == nil {
		return nil
	}
	if harness, ok := a.networkBlocked(); ok {
		cause := sandboxBlocksNetwork(harness, "the Aboard delivery daemon")
		cause.Err = err
		return cause
	}
	cause := daemonInSandbox(harness, fix)
	cause.Err = err
	return cause
}
