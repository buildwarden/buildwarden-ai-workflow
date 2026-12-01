package hosts

import (
	"reflect"
	"strings"
	"testing"
)

var machines = []Machine{
	{Name: "macbook", Hosts: []string{"macos-vz", "qemu-any"},
		Repositories: []string{"o/product", "o/specs"}},
	{Name: "desktop", Hosts: []string{"windows-hyperv", "qemu-any"},
		Repositories: []string{"o/product"}},
}

// TestFind: a machine is found by name, and an unknown name's error lists
// the machines there are.
func TestFind(t *testing.T) {
	m, err := Find(machines, "desktop")
	if err != nil || m.Name != "desktop" {
		t.Fatalf("Find(desktop) = %+v, %v", m, err)
	}
	_, err = Find(machines, "laptop")
	if err == nil || !strings.Contains(err.Error(), "macbook, desktop") {
		t.Errorf("Find(laptop): %v, want an error listing the machines", err)
	}
	if _, err := Find(nil, "laptop"); err == nil || !strings.Contains(err.Error(), "none") {
		t.Errorf("Find in no machines: %v", err)
	}
}

// TestTakers: a host step goes only to a machine that serves the host and
// lists every repository of the item; serving names all that serve it.
func TestTakers(t *testing.T) {
	for _, c := range []struct {
		host        string
		repos       []string
		ok, serving []string
	}{
		{"qemu-any", []string{"o/product"}, []string{"macbook", "desktop"},
			[]string{"macbook", "desktop"}},
		{"qemu-any", []string{"o/product", "o/specs"}, []string{"macbook"},
			[]string{"macbook", "desktop"}},
		{"windows-hyperv", []string{"o/specs"}, nil, []string{"desktop"}},
		{"linux-kvm", []string{"o/product"}, nil, nil},
	} {
		ok, serving := Takers(machines, c.host, c.repos)
		if !reflect.DeepEqual(ok, c.ok) || !reflect.DeepEqual(serving, c.serving) {
			t.Errorf("Takers(%s, %v) = %v, %v; want %v, %v", c.host, c.repos, ok, serving,
				c.ok, c.serving)
		}
	}
	if got := machines[1].Missing([]string{"o/product", "o/specs"}); !reflect.DeepEqual(got,
		[]string{"o/specs"}) {
		t.Errorf("Missing = %v", got)
	}
}

// TestValidate: the machines as configured pass, and each thing Validate
// refuses is refused by name.
func TestValidate(t *testing.T) {
	if errs := Validate(machines); len(errs) != 0 {
		t.Fatalf("valid machines: %v", errs)
	}
	bad := []Machine{
		{Name: "a", Hosts: []string{"qemu-any"}, Repositories: []string{"o/r"}},
		{Name: "a", Hosts: []string{"qemu"}, Repositories: []string{"o/r"}},
		{Name: "b", Hosts: []string{"qemu-any", "qemu-any"}},
		{Name: "c", Repositories: []string{"o/r"}},
		{Hosts: []string{"qemu-any"}},
	}
	var got []string
	for _, e := range Validate(bad) {
		got = append(got, e.Error())
	}
	text := strings.Join(got, "\n")
	for _, want := range []string{"a is listed twice", `host "qemu" is not shaped`,
		"b lists host qemu-any twice", "b lists no repositories", "c serves no host",
		"entry 5 has no name"} {
		if !strings.Contains(text, want) {
			t.Errorf("Validate lacks %q in:\n%s", want, text)
		}
	}
}
