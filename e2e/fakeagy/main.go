// Command fakeagy stands in for Antigravity's agy in tests. It records every message sent
// to a conversation, so tests can check delivery without running agy. It speaks the
// protocol of agy 1.6.4: `agy agentapi send-message <CONVERSATION> <TEXT>` reaches the
// agy process that ANTIGRAVITY_LS_ADDRESS and ANTIGRAVITY_CSRF_TOKEN name, prints JSON,
// and on failure exits 1 with the reason in its error field.
//
// Environment:
//
//	FAKE_AGY_LOG  file that receives one JSON line {"thread","message"} per message
//
// The only token it takes is fake-agy-token. Port 1 is a process that has gone, and the
// conversation 019a0000-0000-7000-8000-0000000000dd doesn't exist.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	args := os.Args[1:]
	switch {
	case len(args) == 1 && args[0] == "--version":
		fmt.Println("1.6.4")
	case len(args) == 4 && args[0] == "agentapi" && args[1] == "send-message":
		send(args[2], args[3])
	default:
		fmt.Fprintln(os.Stderr, "fakeagy: unsupported arguments", args)
		os.Exit(2)
	}
}

func send(conversation, text string) {
	address := os.Getenv("ANTIGRAVITY_LS_ADDRESS")
	switch {
	case address == "":
		fail("ANTIGRAVITY_LS_ADDRESS is not set")
	case strings.HasSuffix(address, ":1"):
		fail(`rpc error: code = Unavailable desc = connection error: desc = "transport: Error while dialing: dial tcp [::1]:1: connect: connection refused"`)
	case os.Getenv("ANTIGRAVITY_CSRF_TOKEN") != "fake-agy-token":
		fail("rpc error: code = Unauthenticated desc = unauthenticated: invalid CSRF token")
	case conversation == "019a0000-0000-7000-8000-0000000000dd":
		fail(`rpc error: code = NotFound desc = not_found: recipient conversation "` + conversation + `" not found`)
	}
	if err := record(conversation, text); err != nil {
		fail(err.Error())
	}
	answer(map[string]any{"response": map[string]any{"sendMessage": map[string]string{"recipientId": conversation, "content": text}}})
}

func record(conversation, text string) error {
	path := os.Getenv("FAKE_AGY_LOG")
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	f, err := root.OpenFile(filepath.Base(path), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	return json.NewEncoder(f).Encode(map[string]string{"thread": conversation, "message": text})
}

func fail(reason string) {
	answer(map[string]any{"response": map[string]any{}, "error": reason})
	os.Exit(1)
}

func answer(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
