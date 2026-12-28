package agy_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/leonidas1712/aboard/server/internal/delivery"
	"github.com/leonidas1712/aboard/server/internal/delivery/agy"
)

const conversation = "019a0000-0000-7000-8000-000000000001"

func alive(delivery.Process) bool { return true }

// What agy answers decides whether messages wait for the conversation, or are reported
// as undeliverable.
func TestHandReadsAgysErrors(t *testing.T) {
	bin := t.TempDir()
	build := exec.CommandContext(context.Background(), "go", "build", "-o", filepath.Join(bin, "agy"), "github.com/leonidas1712/aboard/e2e/fakeagy") //nolint:gosec // builds this repository's fake
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build the fake agy: %v\n%s", err, out)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_AGY_LOG", filepath.Join(t.TempDir(), "log"))
	for name, tc := range map[string]struct {
		id, address, token string
		want               error
		kept               bool
	}{
		"its process has gone":             {conversation, "localhost:1", "fake-agy-token", delivery.ErrBusy, false},
		"another process took its port":    {conversation, "localhost:4000", "old", delivery.ErrBusy, false},
		"the conversation no longer there": {"019a0000-0000-7000-8000-0000000000dd", "127.0.0.1:4000", "fake-agy-token", delivery.ErrTargetAbsent, true},
	} {
		t.Run(name, func(t *testing.T) {
			state := t.TempDir()
			ends := agy.EndpointsIn(state)
			if err := ends.Put(tc.id, agy.Endpoint{Address: tc.address, Token: tc.token}, alive); err != nil {
				t.Fatal(err)
			}
			a := &agy.Adapter{}
			a.UseState(state)
			confirmed, err := a.Hand(context.Background(), delivery.Handover{SessionID: tc.id, Bundle: "hello"})
			if confirmed || !errors.Is(err, tc.want) {
				t.Fatalf("Hand = %v, %v; want %v", confirmed, err, tc.want)
			}
			if _, ok := ends.Get(tc.id); ok != tc.kept {
				t.Fatalf("the address is still recorded: %v, want %v", ok, tc.kept)
			}
		})
	}
	t.Run("no address recorded", func(t *testing.T) {
		a := &agy.Adapter{}
		a.UseState(t.TempDir())
		if _, err := a.Hand(context.Background(), delivery.Handover{SessionID: conversation, Bundle: "hello"}); !errors.Is(err, delivery.ErrBusy) {
			t.Fatalf("Hand = %v, want ErrBusy", err)
		}
	})
}

// The recorded token is private to the person, and messages never leave the machine.
func TestEndpointsArePrivateAndLocal(t *testing.T) {
	state := t.TempDir()
	ends := agy.EndpointsIn(state)
	for _, address := range []string{"example.com:4000", "10.0.0.8:4000", "localhost", "localhost.example.com:1", "0.0.0.0:4000", ""} {
		if err := ends.Put(conversation, agy.Endpoint{Address: address, Token: "t"}, alive); err == nil {
			t.Errorf("recorded the address %q", address)
		}
	}
	for _, id := range []string{"../x", "", "a/b", ".hidden"} {
		if err := ends.Put(id, agy.Endpoint{Address: "localhost:4000", Token: "t"}, alive); err == nil {
			t.Errorf("recorded the conversation %q", id)
		}
	}
	gone := agy.Endpoint{Address: "localhost:4000", Token: "t", Process: delivery.Process{PID: 7}}
	if err := ends.Put(conversation, gone, alive); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(state, "agy-endpoints")
	file := filepath.Join(dir, conversation+".json")
	for path, want := range map[string]os.FileMode{dir: 0o700, file: 0o600} {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != want {
			t.Errorf("%s: %v %v, want mode %o", path, info, err, want)
		}
	}
	// Recording another conversation drops those whose agy has gone.
	other := "019a0000-0000-7000-8000-000000000002"
	if err := ends.Put(other, agy.Endpoint{Address: "[::1]:4001", Token: "t", Process: delivery.Process{PID: 8}},
		func(p delivery.Process) bool { return p.PID == 8 }); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the address of an agy that has gone is still there: %v", err)
	}
}
