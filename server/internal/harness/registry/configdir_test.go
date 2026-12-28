package registry

import "testing"

// fixedConfigDir are the harnesses that have no variable to move their config folder, so
// scripts/sandbox leaves them out rather than let one use the person's real config.
var fixedConfigDir = map[string]bool{"agy": true}

// The contract keeps config_dir optional (spec/README.md: a contract only grows), but a
// bundled profile declares it whenever the harness has a variable for it, so a
// development sandbox (scripts/sandbox) can point the harness at a folder of its own.
func TestEveryBundledProfileDeclaresConfigDir(t *testing.T) {
	for _, h := range Harnesses() {
		p := h.Profile()
		if declared := p.ConfigDir.Env != "" && p.ConfigDir.Default != ""; declared == fixedConfigDir[p.Harness] {
			t.Errorf("the %s profile has no config_dir: add config_dir with env (the variable the harness reads its config folder from) and default (the folder under the home directory), so make sandbox can isolate it, or list it in fixedConfigDir", p.Harness)
		}
	}
}
