package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"

	"github.com/leonidas1712/aboard/server/internal/harness"
)

// namedHooksKey is Aboard's own top-level key in a hooks file of the named-json format,
// where each key names one set of hooks: {"aboard": {<event>: [<entry>]}}.
const namedHooksKey = "aboard"

// foundHook is one Aboard hook found in a harness's hooks file.
type foundHook struct {
	event, matcher, arg string
	handler             map[string]any
}

// aboardEntries returns Aboard's hooks for a harness in a hooks file of either format.
func aboardEntries(data []byte, name string) ([]foundHook, error) {
	var file struct {
		Hooks map[string][]struct {
			Matcher string           `json:"matcher"`
			Hooks   []map[string]any `json:"hooks"`
		} `json:"hooks"`
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, nil
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("read the hooks: %w", err)
	}
	var out []foundHook
	add := func(event, matcher string, handler map[string]any) {
		command, _ := handler["command"].(string)
		if arg, ok := aboardHookArg(command, name); ok {
			out = append(out, foundHook{event, matcher, arg, handler})
		}
	}
	for event, groups := range file.Hooks {
		for _, g := range groups {
			for _, h := range g.Hooks {
				add(event, g.Matcher, h)
			}
		}
	}
	var named struct {
		Aboard map[string][]map[string]any `json:"aboard"`
	}
	if json.Unmarshal(data, &named) == nil {
		for event, handlers := range named.Aboard {
			for _, h := range handlers {
				add(event, "", h)
			}
		}
	}
	return out, nil
}

// mergeNamedHooks is mergeHooks for a file of the named-json format. Other names, and
// anything under Aboard's name that isn't Aboard's, stay as they are.
func mergeNamedHooks(data []byte, name string, specs []harness.Hook) (out []byte, changed bool, err error) {
	root, err := parseJSONObject(data)
	if err != nil {
		return nil, false, err
	}
	set := newJSONObject()
	if raw, ok := root.get(namedHooksKey); ok && string(bytes.TrimSpace(raw)) != "null" {
		if set, err = parseJSONObject(raw); err != nil {
			return nil, false, fmt.Errorf("%s: %w", namedHooksKey, err)
		}
	}
	for _, spec := range specs {
		var handlers []json.RawMessage
		if raw, ok := set.get(spec.Event); ok && string(bytes.TrimSpace(raw)) != "null" {
			if err := json.Unmarshal(raw, &handlers); err != nil {
				return nil, false, fmt.Errorf("%s.%s: %w", namedHooksKey, spec.Event, err)
			}
		}
		want, err := json.Marshal(spec.Handler)
		if err != nil {
			return nil, false, fmt.Errorf("encode hook: %w", err)
		}
		var wantMap map[string]any
		_ = json.Unmarshal(want, &wantMap)
		at := slices.IndexFunc(handlers, func(h json.RawMessage) bool { return isAboardHook(handlerCommand(h), name, spec.Arg) })
		if at < 0 {
			handlers = append(handlers, want)
		} else {
			var have map[string]any
			if json.Unmarshal(handlers[at], &have) == nil && reflect.DeepEqual(have, wantMap) {
				continue
			}
			handlers[at] = want
		}
		if err := setJSON(set, spec.Event, handlers); err != nil {
			return nil, false, err
		}
		changed = true
	}
	if err := setJSON(root, namedHooksKey, set); err != nil {
		return nil, false, err
	}
	removed, err := removeNamedHooks(root, name, specs)
	if err != nil {
		return nil, false, err
	}
	if !changed && !removed {
		return data, false, nil
	}
	out, err = encodeIndented(root)
	return out, true, err
}

// removeNamedHooks takes out Aboard's hooks for a harness that specs doesn't list, and
// the lists and the name left empty by that.
func removeNamedHooks(root *jsonObject, name string, specs []harness.Hook) (bool, error) {
	raw, ok := root.get(namedHooksKey)
	if !ok {
		return false, nil
	}
	set, err := parseJSONObject(raw)
	if err != nil {
		// Not a set of hooks, so none of it is Aboard's.
		return false, nil //nolint:nilerr // the person's own value stays as it is
	}
	changed := false
	for _, event := range slices.Clone(set.keys) {
		list, _ := set.get(event)
		var handlers []json.RawMessage
		if json.Unmarshal(list, &handlers) != nil {
			continue
		}
		seen := map[string]bool{}
		kept := slices.DeleteFunc(slices.Clone(handlers), func(h json.RawMessage) bool {
			arg, ours := aboardHookArg(handlerCommand(h), name)
			if !ours {
				return false
			}
			wanted := !seen[arg] && slices.ContainsFunc(specs, func(s harness.Hook) bool { return s.Event == event && s.Arg == arg })
			seen[arg] = true
			return !wanted
		})
		if len(kept) == len(handlers) {
			continue
		}
		changed = true
		if len(kept) == 0 {
			set.remove(event)
		} else if err := setJSON(set, event, kept); err != nil {
			return false, err
		}
	}
	if !changed {
		return false, nil
	}
	if len(set.keys) == 0 {
		root.remove(namedHooksKey)
		return true, nil
	}
	return true, setJSON(root, namedHooksKey, set)
}

func handlerCommand(raw json.RawMessage) string {
	var h struct {
		Command string `json:"command"`
	}
	_ = json.Unmarshal(raw, &h)
	return h.Command
}
