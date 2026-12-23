# relay-refuses-self-dial: design

Refs: specs = buildwarden-specs@64daf42, relay = buildwarden-relay@3b74434, warden =
buildwarden@4c4d01d4 (each `origin/program/componentization`), kit = `kit-relay-release`,
which changes the same claim.

"The ranges" below are what a host-mode relay refuses today: loopback, unspecified,
private (RFC 1918, RFC 4193), link-local unicast and multicast, 169.254.169.254 and
100.100.100.200.

## Decisions

1. **The brief's approach, unchanged.** A vm-mode relay refuses the ranges beside its build
   link, the claim gains a list of exceptions, and warden a setting that fills it.
2. **One rule for every relay with a build link**, vm and host mode alike, exceptions
   included. A container-mode relay still refuses nothing itself. Why: two modes with the
   same rule need no case of their own, and host mode has no user left after vz-relay-vm.
3. **Only what the relay opens for the build is held to it.** Its queries to its resolvers
   and its requests to a `collector_url` are its own and may go to a private address.
4. **The claim's field is `upstream_allow`**, optional: a non-empty array of strings, each
   an IPv4 address or an IPv4 prefix in CIDR form. IPv4 only, as `build_link` and
   `upstream_dns` are, since the relay VMs have no IPv6.
5. **Each entry lies wholly inside** 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16 or
   169.254.0.0/16, or is 100.100.100.200, and a prefix is its own network address. Any
   other entry is refused. Why: a public address needs no exception and would look like a
   limit; `0.0.0.0/0` would turn the rule off without saying what is opened; and loopback in
   a relay VM is the relay itself. The metadata addresses can be listed, since an operator
   who names one means it.
6. **The build link is never excepted.** An entry inside the claim's `build_link` is
   refused; one that contains it, such as 10.0.0.0/8, is taken, and the link stays refused.
7. **An entry opens every port of its addresses.** Why: the rule it is an exception to is
   by address, and a port can be added to the format later. A name is no entry: what it
   resolves to is the resolver's to say, not the operator's.
8. **A container-mode relay refuses a claim that carries the field**, as it does
   `build_link`: it would have no effect there.
9. **The Go relay does not change.** It stays held to `relay-claim` and `relay-guest-api`
   v0.1.0, the pins it has, and the new rule is listed under Known divergences in both. So
   each VM driver's gap closes when it adopts the Rust relay (M6), not with this item. Why:
   it is retired there, and a rule in it would be written, reviewed and validated on four
   hosts to be removed.
10. **The setting is `[vm] upstream_allow`**, beside `[vm] dns` and `build_link`, which are
    likewise for every VM driver and ignored by the container driver. No flag and no
    variable, as `dns` has none. warden sends it itself: the driver contract does not
    change, and no driver sees it.
11. **The setting may come from whichever config file warden reads** (Jeff, q1), the
    repository's own `./warden.toml` included, as every other setting may.
12. **A relay that does not know the field stops the build.** warden does not claim again
    without it, unlike the kit's `upstream_system_ca`: in host mode the listed mirror would
    then be refused without a word.

## How it works

Specifications, in the v0.2.0 that is still unreleased:

- `relay-guest-api`, GUEST-46: a relay with a build link MUST refuse the ranges besides the
  link, except an address `upstream_allow` lists. A name is still refused when any address
  it resolves to is refused, after the exceptions.
- `relay-claim`: a new CLAIM-56 for the field and its rules (decisions 4 to 6, 8), the field
  in the table, the example and `v1.config.schema.json`, and CLAIM-41 pointing to GUEST-46.
- The harness's stand-in relay follows, and each changelog says so.

Relay:

```
refuses(addr):
    addr mapped into IPv6 is held to the IPv4 rule
    no build link (container mode):  no
    addr inside the build link:      yes
    addr in an upstream_allow entry: no
    otherwise:                       addr is in the ranges
```

`Egress.frames` and `Segment.frames` then decide nothing and go.

warden: `build`, `shell` and `doctor` with a VM driver check the list, by the claim's own
rules and against the resolved build link, before anything is created (Jeff, q2; UX-08: a run
that does not use the setting does not check it); and
`driver.Session` puts it in the claim. An empty list is no exceptions, and the field is left
out. `cmd/collector` takes the same list.

**Merge order**: specs, relay, warden. Jeff makes the development tags of `relay-claim`,
`relay-guest-api` and `conformance` once specs has merged; until then the relay pins its
commit (`INTERIM`). warden needs no new pin (decision 9). Its entry is built on
kit-relay-release's change to `relaycfg.Config` and `driver.Session`: if that has merged, on
the trunk, and if not, whichever merges second takes the other in.

## What a user sees

- **`[vm] upstream_allow`**, unset by default:

  ```toml
  [vm]
  upstream_allow = ["10.20.0.80", "192.168.7.0/24"]
  # private addresses builds may reach through the relay (every VM driver)
  ```

- A bad entry stops `build`, `shell` and `doctor` with a VM driver, before anything is
  created. A container build, or a command such as `clean`, ignores it:

  ```
  [warden] ERROR: [vm] upstream_allow in <file>: "<entry>" <reason>
    To fix: list private IPv4 addresses or networks, e.g. upstream_allow = ["10.20.0.80"], or remove it
  ```

  The reasons: `is not an IPv4 address or network`; `is not a network address (did you mean
  <prefix>?)`; `is not a private or link-local address: a build reaches public addresses
  without it, and never loopback`. And, for an entry inside the build link, `is inside the build
  link <prefix>`.
- Each build with exceptions prints one line: `[warden] Builds may reach 10.20.0.80,
  192.168.7.0/24 through the relay ([vm] upstream_allow in <file>)`. `warden doctor` prints
  the same for a VM driver.
- With a driver that still has the Go relay, setting it stops the build:

  ```
  [warden] ERROR: this driver's relay does not take [vm] upstream_allow (<the relay's reply>)
    To fix: remove [vm] upstream_allow from <file> for builds with this driver
  ```

- The build gets the `502 upstream unreachable` it gets today for a refused address. The
  relay's log says why: `<host> resolves to <address>, which is refused: a private or local
  address that upstream_allow does not list`. For an address in the build link it stays as
  it is. At the claim the log names the exceptions, or `upstream exceptions: none`.
- The claim's refusals: `400 invalid claim: upstream_allow: <reason>`, and in container mode
  `400 claim refused: upstream_allow: container mode does not take one`.
- `cmd/collector` gets `-upstream-allow`, comma-separated, empty by default.
- The guide: `configuration.md` (the setting; its place in "Building a repository you do not
  control"), `corporate-networks.md` (an internal registry, module proxy or mirror on a
  private address has to be listed with a VM driver, once that driver has the Rust relay),
  `network-isolation.md` (its table says a metadata service is unreachable in VM modes,
  which is not so today) and `overview.md`; in the relay, `docs/running.md`. The guide says
  to list the mirror's own address and not its network, which can hold the host too: qemu's
  10.0.2.2, or the Mac at 192.168.64.1. The drivers' guides change at their adoption.

## Defaults and fallbacks

- No exceptions by default, in the claim and in warden. Nothing is excepted on its own: not
  the resolvers' addresses, nor a `collector_url`'s.
- No fallback: decision 12.

## Security

This narrows what a build reaches through a relay VM: the host's services at private
addresses, its LAN and the metadata services, which the relay carried until now. The rule is
in the relay's dialer, after resolution and on the very addresses dialled, so a name that
changes its answer gains nothing.

What stays open: a public address the host holds, and one in 100.64.0.0/10, which host mode
carries too; every port of a listed address; and each VM driver until it has the Rust relay.

The setting widens it, and with decision 11 the repository being built can set it in its own
`./warden.toml` on a machine that names no config file. That file can already choose the
container driver, whose relay refuses nothing, and from M6 the relay itself
(`relay_source`), so a rule for this key alone would not hold such a repository back. The
guide's answer stays: name the file. The line each build prints shows it.

## Tests

- **Suites** (`relay-guest-api`): the case for the ranges, host mode's until now, applies to
  every relay with a build link. New: with `upstream_allow` naming an address and a prefix,
  a name that resolves to a listed address and to the origin is served by the origin, in
  either order; one beside them, an unlisted one and the build link inside a listed prefix
  are still `502`. The harness's own servers are at documentation addresses and its links in
  100.64.0.0/10, neither in the ranges, so it needs no exception.
- **Suites** (`relay-claim`): each refused entry, an empty list, an entry inside the build
  link, container mode's refusal, and an accepted claim after each.
- **Relay, unit**: the ranges and the exceptions by address, in vm and host mode, mapped
  addresses included, and that a listed address is dialled; a resolver and a `collector_url`
  at private addresses are reached with no exception. The unikernel's test that a private address is allowed now
  expects the refusal: the brief reverses that behaviour, and a comment says so.
- **Relay, CI**: both suites against the vm, host, container, appliance and unikernel
  targets, as today.
- **warden, unit**: each reason, the link check, the printed line, `doctor`, the field in the
  claim and absent when there are none, the container driver ignoring it, and a relay that
  refuses it as unknown.
- No native host: nothing here is a host's own, and each driver's adoption runs its own
  cases with this relay.
