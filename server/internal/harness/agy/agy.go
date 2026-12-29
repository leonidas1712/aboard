// Package agy is Antigravity's command line, agy: its profile, read by the generic
// implementation, and what the profile can't say. Its hooks have an input and output of
// their own, one event covers both a turn's start and its tool boundaries, and a
// conversation is reached at an address only the commands its agent runs can see.
package agy

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/leonidas1712/aboard/server/internal/delivery"
	deliveryagy "github.com/leonidas1712/aboard/server/internal/delivery/agy"
	"github.com/leonidas1712/aboard/server/internal/harness"
)

// Harness is agy.
type Harness struct {
	*harness.Generic
}

var (
	_ harness.HookDialect    = (*Harness)(nil)
	_ harness.SessionReacher = (*Harness)(nil)
)

// New returns agy's harness.
func New() *Harness { return &Harness{harness.MustLoad(deliveryagy.Name)} }

// Adapter sends bundles with `agy agentapi send-message`.
func (h *Harness) Adapter(string) delivery.Adapter { return &deliveryagy.Adapter{} }

// Fix says how to fix a delivery the adapter stopped.
func (h *Harness) Fix(reason string) string {
	if reason == delivery.ReasonTargetAbsent {
		return "open the conversation again with agy --conversation, then run aboard resume in it"
	}
	return ""
}

// HookCall splits PreInvocation, which agy runs before each call to the model, into a
// turn's start and the boundaries after its tool calls.
func (h *Harness) HookCall(event string, in harness.HookInput) (harness.Call, bool) {
	c, ok := h.Generic.HookCall(event, in)
	if n := in.ModelCalls; n != nil && (c.Op == harness.OpPrompt && *n > 0 || c.Op == harness.OpTool && *n == 0) {
		c.Op = harness.OpNone
	}
	return c, ok
}

// DecodeHookInput reads agy's hook input. A sub-agent's conversation has an id of its
// own and names the one the person talks to as its root.
func (h *Harness) DecodeHookInput(data []byte) (harness.HookInput, error) {
	var raw struct {
		ConversationID     string   `json:"conversationId"`
		RootConversationID string   `json:"rootConversationId"`
		HookEventName      string   `json:"hookEventName"`
		LastUserInput      string   `json:"lastUserInput"`
		Cwd                string   `json:"cwd"`
		WorkspacePaths     []string `json:"workspacePaths"`
		InvocationNum      *int     `json:"invocationNum"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return harness.HookInput{}, fmt.Errorf("read agy's hook input: %w", err)
	}
	in := harness.HookInput{
		Cwd: raw.Cwd, SessionID: raw.ConversationID, HookEventName: raw.HookEventName,
		Prompt: raw.LastUserInput, ModelCalls: raw.InvocationNum,
	}
	if in.Cwd == "" && len(raw.WorkspacePaths) > 0 {
		in.Cwd = raw.WorkspacePaths[0]
	}
	if root := raw.RootConversationID; root != "" && root != raw.ConversationID {
		in.SessionID, in.AgentID = root, raw.ConversationID
	}
	return in, nil
}

// HookContext adds text to the turn as a system message.
func (h *Harness) HookContext(text string) any {
	type message struct {
		SystemMessage string `json:"systemMessage"`
	}
	type step struct {
		SystemMessage message `json:"systemMessage"`
	}
	return struct {
		InjectSteps []step `json:"injectSteps"`
	}{[]step{{message{text}}}}
}

// NoteSession records the address and token agy gave this command, unless a sub-agent
// runs it.
func (h *Harness) NoteSession(e harness.Env, dir string, proc delivery.Process, alive func(delivery.Process) bool) error {
	id := h.Profile().Identity
	session, root := strings.TrimSpace(e.Getenv(id.Env)), strings.TrimSpace(e.Getenv(id.RootEnv))
	address := e.Getenv(deliveryagy.AddressEnv)
	if session == "" || address == "" || root != "" && root != session {
		return nil
	}
	return deliveryagy.EndpointsIn(dir).Put(session, deliveryagy.Endpoint{Address: address, Token: e.Getenv(deliveryagy.TokenEnv), Process: proc}, alive)
}

// Reachable reports whether the recorded address is of the process the conversation
// runs in now.
func (h *Harness) Reachable(dir, session string, proc delivery.Process) bool {
	ep, ok := deliveryagy.EndpointsIn(dir).Get(session)
	return ok && ep.Process == proc
}
