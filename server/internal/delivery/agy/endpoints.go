package agy

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/leonidas1712/aboard/server/internal/delivery"
)

// The variables agy gives the commands an agent runs, for its agentapi.
const (
	AddressEnv = "ANTIGRAVITY_LS_ADDRESS"
	TokenEnv   = "ANTIGRAVITY_CSRF_TOKEN" //nolint:gosec // the variable's name, not a token
)

// Endpoint is where a running conversation is reached. The token only opens that agy
// process, on this machine, for as long as it runs.
type Endpoint struct {
	Address string           `json:"address"`
	Token   string           `json:"token"`
	Process delivery.Process `json:"process"`
}

// Endpoints records the address of each running conversation, one file each that only
// the person can read. Nothing prints or logs what they hold.
type Endpoints struct{ dir string }

// conversationID is what agy's conversation ids look like. It names a file.
var conversationID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,127}$`)

func (e Endpoints) path(session string) string { return filepath.Join(e.dir, session+".json") }

// Get returns a conversation's recorded address.
func (e Endpoints) Get(session string) (Endpoint, bool) {
	var ep Endpoint
	if e.dir == "" || !conversationID.MatchString(session) {
		return ep, false
	}
	raw, err := os.ReadFile(e.path(session))
	if err != nil || json.Unmarshal(raw, &ep) != nil || !local(ep.Address) || ep.Token == "" {
		return Endpoint{}, false
	}
	return ep, true
}

// Put records a conversation's address, and drops those of agy processes that have
// gone. It refuses an address on another machine, where messages must never be sent.
func (e Endpoints) Put(session string, ep Endpoint, alive func(delivery.Process) bool) error {
	switch {
	case e.dir == "" || !conversationID.MatchString(session):
		return fmt.Errorf("%q is not an agy conversation id", session)
	case !local(ep.Address):
		return fmt.Errorf("%s is not an address on this machine", AddressEnv)
	case ep.Token == "" || strings.ContainsAny(ep.Token, "\x00\r\n"):
		return fmt.Errorf("%s holds no usable token", TokenEnv)
	}
	if have, ok := e.Get(session); ok && have == ep {
		return nil
	}
	if err := os.MkdirAll(e.dir, 0o700); err != nil {
		return fmt.Errorf("create the folder for agy addresses: %w", err)
	}
	e.sweep(alive)
	raw, err := json.Marshal(ep)
	if err != nil {
		return fmt.Errorf("encode an agy address: %w", err)
	}
	// CreateTemp makes the file 0600.
	tmp, err := os.CreateTemp(e.dir, ".endpoint-*")
	if err != nil {
		return fmt.Errorf("record an agy address: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, err = tmp.Write(raw)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), e.path(session))
	}
	if err != nil {
		return fmt.Errorf("record an agy address: %w", err)
	}
	return nil
}

// Forget drops a conversation's address if it is still ep.
func (e Endpoints) Forget(session string, ep Endpoint) {
	if have, ok := e.Get(session); ok && have == ep {
		_ = os.Remove(e.path(session))
	}
}

func (e Endpoints) sweep(alive func(delivery.Process) bool) {
	files, _ := filepath.Glob(filepath.Join(e.dir, "*.json"))
	for _, f := range files {
		session := strings.TrimSuffix(filepath.Base(f), ".json")
		if ep, ok := e.Get(session); !ok || !alive(ep.Process) {
			_ = os.Remove(f)
		}
	}
}

// local reports whether an address is host:port on this machine.
func local(address string) bool {
	host, port, err := net.SplitHostPort(address)
	if err != nil || port == "" {
		return false
	}
	ip := net.ParseIP(host)
	return host == "localhost" || ip != nil && ip.IsLoopback()
}
