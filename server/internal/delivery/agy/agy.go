// Package agy is the delivery adapter for Antigravity's agy. It hands bundles to a
// conversation with `agy agentapi send-message`, which starts a turn when the
// conversation is idle. The command needs the address and token of the agy process the
// conversation runs in, which agy gives only to the commands the agent runs: every
// aboard command run there records them (endpoints.go), and this adapter reads them.
package agy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/leonidas1712/aboard/server/internal/delivery"
)

// Name is the harness's name.
const Name = "agy"

// Adapter runs the agy command found on the PATH.
type Adapter struct {
	// Endpoints is where the addresses of the running conversations are recorded.
	Endpoints Endpoints
	alive     func(delivery.Process) bool
}

var _ delivery.StateAdapter = (*Adapter)(nil)

// UseState has the adapter read the addresses recorded under the machine's state folder.
func (a *Adapter) UseState(dir string, alive func(delivery.Process) bool) {
	a.Endpoints, a.alive = EndpointsIn(dir), alive
}

// errorCode is the code agy's answer names, the only part of its error that is reported:
// the rest is another program's text.
var errorCode = regexp.MustCompile(`\bcode = ([A-Za-z]+)\b`)

// Harness returns "agy".
func (*Adapter) Harness() string { return Name }

// Validate accepts any conversation: a sub-agent's commands are refused before they
// reach the daemon, and agy says whether a conversation exists only as it is sent to.
func (*Adapter) Validate(context.Context, string) error { return nil }

// WaitsForIdle is false: agy takes a message at any time.
func (*Adapter) WaitsForIdle() bool { return false }

// Hand sends the bundle to the conversation. The message is passed as an argument,
// never through a shell, and agy's acceptance confirms it. A conversation with no
// address, or whose agy process has gone, is busy: its messages wait for its next turn
// or for the address of the process it is resumed in.
func (a *Adapter) Hand(ctx context.Context, h delivery.Handover) (bool, error) {
	if h.Bundle == "" {
		return false, errors.New("agy agentapi: empty bundle")
	}
	ep, ok := a.Endpoints.Get(h.SessionID)
	if !ok {
		return false, fmt.Errorf("%w: no address recorded for the conversation", delivery.ErrBusy)
	}
	if !a.alive(ep.Process) {
		// Another program may have its port by now.
		a.Endpoints.Forget(h.SessionID, ep)
		return false, fmt.Errorf("%w: the agy process with the conversation's address has gone", delivery.ErrBusy)
	}
	path, err := exec.LookPath("agy")
	if err != nil {
		return false, fmt.Errorf("agy agentapi: %w", err)
	}
	var stdout bytes.Buffer
	cmd := exec.CommandContext(ctx, path, "agentapi", "send-message", h.SessionID, h.Bundle) //nolint:gosec // agy, found on the PATH, with the session and text as arguments of their own
	cmd.Env = environment(h.SessionID, ep)
	cmd.Stdout, cmd.Stderr = &stdout, io.Discard
	runErr := cmd.Run()
	var answer struct {
		Error    string `json:"error"`
		Response struct {
			SendMessage struct {
				RecipientID string `json:"recipientId"`
			} `json:"sendMessage"`
		} `json:"response"`
	}
	parseErr := json.Unmarshal(stdout.Bytes(), &answer)
	code := "no error code"
	if m := errorCode.FindStringSubmatch(answer.Error); m != nil {
		code = m[1]
	}
	switch {
	case ctx.Err() != nil:
		return false, fmt.Errorf("agy agentapi send-message: %w", ctx.Err())
	case code == "Unavailable", code == "Unauthenticated":
		// The process has another address by now.
		a.Endpoints.Forget(h.SessionID, ep)
		return false, fmt.Errorf("%w: agy answered %s", delivery.ErrBusy, code)
	case code == "NotFound":
		return false, fmt.Errorf("%w: agy answered NotFound", delivery.ErrTargetAbsent)
	case answer.Error != "":
		return false, fmt.Errorf("agy agentapi send-message: %s", code)
	case runErr != nil:
		return false, fmt.Errorf("agy agentapi send-message: %w", runErr)
	case parseErr != nil:
		return false, errors.New("agy agentapi send-message: the answer isn't JSON")
	case answer.Response.SendMessage.RecipientID != h.SessionID:
		return false, errors.New("agy agentapi send-message: the answer doesn't say the conversation took it")
	}
	return true, nil
}

// environment is this process's, with the conversation's address in place of any the
// daemon inherited from the session it was started in.
func environment(session string, ep Endpoint) []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "ANTIGRAVITY_") {
			env = append(env, kv)
		}
	}
	return append(env, "AGY_CLI_DISABLE_AUTO_UPDATE=true",
		"ANTIGRAVITY_CONVERSATION_ID="+session, AddressEnv+"="+ep.Address, TokenEnv+"="+ep.Token)
}

// EndpointsIn returns the addresses recorded under a state folder.
func EndpointsIn(state string) Endpoints {
	return Endpoints{dir: filepath.Join(state, "agy-endpoints")}
}
