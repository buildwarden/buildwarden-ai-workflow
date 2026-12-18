package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The native session's settings: the shared file, and a machine's own.
const (
	nativeBase     = "native/settings.native.json"
	nativeMachines = "native/machines"
)

// machineRules is native/machines/<machine>.json: what one machine's
// sessions may do beyond the shared settings. Why says why, for the review
// that adds it. Lift names shared deny rules this machine drops; Allow and
// Deny are added to the shared lists.
type machineRules struct {
	Why   string   `json:"why"`
	Allow []string `json:"allow"`
	Deny  []string `json:"deny"`
	Lift  []string `json:"lift"`
}

// sudoAll is the allow rule that lets a session run any command as root.
const sudoAll = "Bash(sudo:*)"

// nativeSettings is wf native -settings: it prints the shared settings with
// the machine's rules, when it has a file, applied.
func (e *env) nativeSettings(machine string) error {
	raw, err := os.ReadFile(nativeBase)
	if err != nil {
		return err
	}
	var base map[string]any
	if err := json.Unmarshal(raw, &base); err != nil {
		return fmt.Errorf("%s: %v", nativeBase, err)
	}
	perms, _ := base["permissions"].(map[string]any)
	allow, okA := strs(perms["allow"])
	deny, okD := strs(perms["deny"])
	if !okA || !okD {
		return fmt.Errorf("%s: permissions.allow and .deny must be lists", nativeBase)
	}
	name := filepath.Join(nativeMachines, machine+".json")
	raw, err = os.ReadFile(name)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return err
	default:
		if allow, deny, err = applyMachine(raw, allow, deny); err != nil {
			return fmt.Errorf("%s: %v", name, err)
		}
	}
	perms["allow"], perms["deny"] = allow, deny
	out, err := json.MarshalIndent(base, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(e.stdout, string(out))
	return nil
}

// applyMachine applies a machine file to the shared rules. A lift that names
// no shared deny, or an allow that a deny still refuses, is an error: the
// file then says something that is not so. When the result allows sudoAll,
// each shared Bash deny is also denied after "sudo ", so sudo is not a way
// past it.
func applyMachine(raw []byte, allow, deny []string) (a, d []string, err error) {
	var r machineRules
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(r.Why) == "" {
		return nil, nil, errors.New("no why")
	}
	for _, l := range r.Lift {
		if !slices.Contains(deny, l) {
			return nil, nil, fmt.Errorf("lift %s: no shared deny names it", l)
		}
		deny = slices.DeleteFunc(deny, func(d string) bool { return d == l })
	}
	for _, x := range r.Allow {
		if slices.Contains(deny, x) {
			return nil, nil, fmt.Errorf("allow %s: still denied; lift it", x)
		}
	}
	allow = append(allow, r.Allow...)
	if slices.Contains(allow, sudoAll) {
		deny = append(deny, sudoCopies(deny)...)
	}
	return allow, append(deny, r.Deny...), nil
}

// sudoCopies is each Bash rule of deny that is not about sudo, after "sudo ".
func sudoCopies(deny []string) []string {
	var out []string
	for _, d := range deny {
		rule, ok := strings.CutPrefix(d, "Bash(")
		if ok && !strings.HasPrefix(rule, "sudo") {
			out = append(out, "Bash(sudo "+rule)
		}
	}
	return out
}

// strs reads a JSON list of strings; ok is false for anything else.
func strs(v any) (out []string, ok bool) {
	list, ok := v.([]any)
	for _, x := range list {
		s, isStr := x.(string)
		if !isStr {
			return nil, false
		}
		out = append(out, s)
	}
	return out, ok
}
