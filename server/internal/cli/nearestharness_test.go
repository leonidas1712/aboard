package cli

import "testing"

// Codex and agy can each start the other, which then inherits the outer one's variables.
// The process a command runs under says which session is its own.
func TestNearestHarnessHidesTheOuterOnesVariables(t *testing.T) {
	both := map[string]string{"CODEX_THREAD_ID": "c", "CODEX_HOME": "/h", "ANTIGRAVITY_CONVERSATION_ID": "a"}
	for _, c := range []struct{ under, codex, agy string }{
		{"codex", "c", ""},
		{"agy", "", "a"},
		{"node", "c", "a"},
	} {
		get := nearestHarness(func(k string) string { return both[k] }, func() string { return c.under })
		if got := [3]string{get("CODEX_THREAD_ID"), get("ANTIGRAVITY_CONVERSATION_ID"), get("CODEX_HOME")}; got != [3]string{c.codex, c.agy, "/h"} {
			t.Errorf("under %s: %v", c.under, got)
		}
	}
}
