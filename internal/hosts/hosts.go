// Package hosts is the native machines of config.yaml: the host names each
// serves and the repositories it has cloned. A host step goes to whichever
// machine serving the host next takes steps, and only to one that lists
// every repository of the item (DESIGN.md, D7).
package hosts

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Machine is one native machine.
type Machine struct {
	Name string `yaml:"name"`
	// Hosts are the host names its native session serves. A host may be
	// listed on several machines.
	Hosts []string `yaml:"hosts"`
	// Repositories are those the machine has a clone of.
	Repositories []string `yaml:"repositories"`
	Note         string   `yaml:"note,omitempty"`
}

// hostRe is a host name's shape, <word>-<word>: macos-vz, qemu-any.
var hostRe = regexp.MustCompile(`^[a-z0-9]+-[a-z0-9]+$`)

// isHost reports whether name is shaped as a host name.
func isHost(name string) bool { return hostRe.MatchString(name) }

// Find returns the machine named name.
func Find(ms []Machine, name string) (*Machine, error) {
	var names []string
	for i := range ms {
		if ms[i].Name == name {
			return &ms[i], nil
		}
		names = append(names, ms[i].Name)
	}
	return nil, fmt.Errorf("no machine %q in config.yaml's machines (it lists: %s)", name,
		orNone(names))
}

// Missing returns the repositories of the list that the machine does not
// list.
func (m *Machine) Missing(repositories []string) []string {
	var out []string
	for _, r := range repositories {
		if !slices.Contains(m.Repositories, r) {
			out = append(out, r)
		}
	}
	return out
}

// Takers returns the names of the machines that serve the host and list
// every repository, and of all the machines that serve it.
func Takers(ms []Machine, host string, repositories []string) (ok, serving []string) {
	for i := range ms {
		m := &ms[i]
		if !slices.Contains(m.Hosts, host) {
			continue
		}
		serving = append(serving, m.Name)
		if len(m.Missing(repositories)) == 0 {
			ok = append(ok, m.Name)
		}
	}
	return ok, serving
}

// Validate returns what is wrong with the machines: a name missing or
// repeated, no host, a host not shaped <word>-<word> or listed twice, and
// no repositories.
func Validate(ms []Machine) []error {
	var out []error
	bad := func(format string, args ...any) {
		out = append(out, fmt.Errorf("config.yaml: machines: "+format, args...))
	}
	seen := map[string]bool{}
	for i, m := range ms {
		if m.Name == "" {
			bad("entry %d has no name", i+1)
			continue
		}
		if seen[m.Name] {
			bad("%s is listed twice: keep one entry", m.Name)
		}
		seen[m.Name] = true
		if len(m.Hosts) == 0 {
			bad("%s serves no host: list its hosts or remove it", m.Name)
		}
		for j, h := range m.Hosts {
			if !isHost(h) {
				bad("%s: host %q is not shaped <word>-<word>", m.Name, h)
			}
			if slices.Contains(m.Hosts[:j], h) {
				bad("%s lists host %s twice", m.Name, h)
			}
		}
		if len(m.Repositories) == 0 {
			bad("%s lists no repositories: name each one it has a clone of", m.Name)
		}
	}
	return out
}

func orNone(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}
