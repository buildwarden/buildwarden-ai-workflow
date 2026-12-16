# relay-control-plane-build-link: design

## Decisions

1. **The brief's approach, unchanged.** The Go relay binds 8300, 80, 443
   and 53 to the build-link address in vm mode, as the Rust relay does: an
   exception to the Go relay's freeze, for security (program a4 exempts a
   security fix). `tools/relay-vm/init` and the relay's `appliance/init`
   accept on the NAT interface only established traffic and 8301 until the
   claim, and drop the rest. The relay guest API gains a GUEST rule that the
   control plane is reachable from the build link only, with a conformance
   case; DRV-79 gains one sentence that another build's endpoint reached
   through the relay's upstream is not the relay answering. Proved natively
   by two concurrent builds on windows-hyperv. *(Changed by Jeff at the
   final design review: both proofs move to release testing, decision 12.)*
2. **The GUEST rule covers every build-facing service of the guest API, not
   only the control plane (Jeff, q1.1).** DNS, the proxy, interception and
   the control plane. The fix is specified as a security item in terms of the
   build-link contract: GUEST-57 and the DRV-79 sentence. Why: the problem's
   third harm, traffic put into B's ledger, goes through B's proxy, and the
   case checks five ports instead of one.
3. **The GUEST rule binds the relay's own part.** On a kernel interface the
   relay serves those services at the relay's address and at no address it
   holds on another interface; on a frame link it serves them only through
   the frame link, as host mode does today. Dropping what reaches the
   relay's address over another interface is the environment's, as
   redirecting the build's connections already is (the spec's Scope, seam
   7): the relay VM's init in the reference implementation, the appliance's
   init in the Rust relay. Why: the suite can test what the relay serves, not
   the host's routing, and it keeps GUEST-2's split between relay and
   driver.
4. **The rule applies to a relay with a build link (vm mode, host mode).** A
   container-mode relay keeps serving at the relay's address (GUEST-2), and
   what reaches it from its other networks is the driver's, as what it may
   reach is under GUEST-46. Why: the brief puts container mode's reach out of
   scope (build-link-container).
5. **The NAT-side firewall admits `ESTABLISHED,RELATED` and new TCP 8301,
   and drops everything else on the upstream interface.** `RELATED` keeps
   the ICMP errors of the relay's own upstream connections (fragmentation
   needed), as the existing `FORWARD` rule does. 8301 stays admitted for the
   whole boot: the relay closes its claim listener once the claim is
   answered (`relaycfg.Serve`; relay-native's claim endpoint likewise), so
   "until the claim" is the listener's life, and the tunnel the orchestrator
   opened on 8301 before the claim is an established flow.
6. **No new flag, environment variable, boot key or claim field.** The vm
   mode's bind address follows from the claim: the `build_link`'s relay
   address, or, with none, the address the build interface already holds
   (RELAY-08).
7. **The two inits keep one rule set.** The appliance's init says it carries
   "the Go relay's rules, unchanged"; both change the same way in this item,
   so that line stays true.
8. **The DRV-79 sentence** follows "What the relay carries upstream on the
   build's behalf is the relay answering, ...":

   > An endpoint of another build that the relay reaches upstream, such as
   > another build's relay on a network the two relays share, is not the
   > relay answering: it is another build's endpoint, which the first point
   > forbids.

9. **The GUEST rule** is GUEST-57, the next number, under Transport, "On a
   kernel interface" being replaced by a paragraph that holds for both
   kinds of link. Its text (with decision 2's scope):

   > **GUEST-57.** A relay with a build link (vm mode, and host mode) MUST
   > serve DNS, the HTTP proxy, TLS interception and the control plane on
   > the build link alone. On a kernel interface it MUST bind them to the
   > relay's address and to no address it holds on another interface; on a
   > frame link it MUST NOT serve them on any other interface.
   >
   > That nothing reaches the relay's address over another interface is the
   > driver's (seam 7), as redirecting the build's connections is: in the
   > reference implementation the relay virtual machine's init drops every
   > new flow on its upstream interface but the claim's. A container-mode
   > relay serves them at the relay's address (GUEST-2); what reaches it
   > from its other networks is the driver's, as what it may reach is
   > (GUEST-46).

   GUEST-2's note "The Go relay binds those ports on every address it has
   ..." becomes: in vm mode the Go relay binds them at the relay's address
   only; in container mode on every address it has. The Conformance section
   lists GUEST-57 for a relay with a build link.
10. **buildwarden's spec pins do not move.** buildwarden pins
    `relay-guest-api@v0.1.0`; the trunk's next version carries v0.2.0's
    cases (GUEST-43's `null` roots among them), which the frozen Go relay is
    not held to. The new case runs in buildwarden-relay's CI against the
    Rust relay's vm targets; the builder runs it once from the specs branch
    against buildwarden's `tools/conformance/targets/relay-vm.toml` and
    names the result in the note.
11. **buildwarden-relay's pin names the specs PR's head commit** (relaxed
    pinning, as `conformance/README.md` describes) and stays at that commit
    after the specs PR merges, with no tag (Jeff, q1.3). The other four
    conformance pins and `parity/driver`'s harness line move to the same
    commit, content-identical to 7e189d1 but for relay-guest-api, so that
    every pin names one commit, as the gate requires (Jeff, q2).
12. **Both of this fix's system-level proofs are release testing, not per
    pull request and not a native step of this item (Jeff, final design
    review: "it should be part of the release testing, not the per-PR smoke
    set because of its high cost and hardware requirements"; "Both, move
    them to release testing").**
    - The new conformance case does not join the appliance's smoke set. It
      runs against both appliances in `qualification.yml` (the `qualify`
      label, release and pre-release tags), as every suite does there. The
      per-PR `conformance` job keeps running the whole suite, the new case
      included, against `relay-vm.toml`, the relay-native exec target, as it
      does every case: no appliance and no qemu.
    - The two-build case on windows-hyperv (below) is not this item's: it
      goes to the idea `relay-release-image-driver-integration`, the release
      integration test of each relay image under a real driver, as the case
      it starts from. The item names no host.

## How it works

Merge order: buildwarden-specs first; then buildwarden and buildwarden-relay,
in either order. Both entries name buildwarden-specs in `after` (Jeff, q1.2),
so `wf` holds their merges until the specs merge.

**buildwarden-specs** (`relay-guest-api/`):

- `v1.md`: GUEST-57 and the GUEST-2 note (decision 9); the Conformance
  section; nothing in Known divergences, since the Go relay meets the rule
  once buildwarden's entry merges.
- `CHANGELOG.md`: a bullet under v0.2.0, the version it will be released as.
- `cases/`: one case citing GUEST-57, beside `interfacePorts`. It applies to
  a target that declares a `build_link` (vm and host mode) and is not
  applicable in container mode (`address_by_launcher`). It starts and claims
  a relay, waits until the build side answers `GET /health` on 8300 (D19:
  vm mode may still be binding at the claim's 200), then, standing in for
  another build's relay that tunnels its build's requests onto the network
  the two relays share (Jeff, q1.1), from the harness's upstream side at the
  relay's upstream address, which the claim endpoint's address names and
  which such a peer can guess or predict: opens TCP to 8300, 80, 443 and 53,
  and sends one DNS
  query over UDP to 53. It passes when no TCP connection is accepted
  (refused, or not accepted within the suite's bound) and no DNS reply comes
  within the bound. A failure names each port that answered.

**buildwarden:**

- `cmd/relay` and `relay/`: in vm mode the relay binds 53/udp, 53/tcp, 80,
  443 and 8300 at its `SelfIP` (decision 6). Container mode keeps `:port`;
  host mode keeps its netstack listeners. The DHCP responder is already
  bound to the build interface, and the claim listener is unchanged.
- `tools/relay-vm/init`: on `NAT_IF`, after the existing rules and before the
  relay starts: accept `ESTABLISHED,RELATED`, accept new TCP 8301, drop the
  rest. The header's topology comment names the rule. `udhcpc -q` has left
  before the rules are set, so the upstream lease needs no exception.
- `specs/driver-contract/v1.md`: the DRV-79 sentence (decision 8).
- The docs the change makes stale: `docs/book/src/concepts/network-isolation.md`
  (the relay VM's iptables list, and the Hyper-V paragraph: no relay serves
  anything on the NAT switch but its claim port);
  `docs/book/src/concepts/overview.md` (the relay's bind line, per mode,
  FLOW-15); `docs/book/src/contributing/structure.md` ("VM mode: same as
  container" binds no longer the same).

**buildwarden-relay:**

- `appliance/init`: the same three rules on `NAT_IF` (decision 7).
- `docs/running.md`: the Firewall paragraph gains the upstream side.
  `CONTRIBUTING.md`: the smoke list is unchanged (decision 12), and "No case checks the
  firewall's rules themselves" says what the new case checks and what it
  does not (the drops themselves).
- `conformance/*/go.mod`, `parity/driver/go.mod`, `xtask`'s one interim
  commit and `conformance/README.md`: the pins (decision 11). `relay-native` changes nothing: it binds at the relay's
  address already.

## What a user sees

- From the relay VM's upstream network (the Hyper-V Internal NAT switch, the
  qemu user network, the firecracker slot's upstream link), a relay VM, Go or
  appliance, answers nothing but TCP 8301 while its claim listener is open:
  TCP 53, 80, 443 and 8300, UDP 53 and ICMP echo get no reply. Before, they
  were served.
- From inside a build, a request through its own relay to another relay's
  upstream address is answered `502 upstream unreachable` (GUEST-46's
  existing reply), after the relay's dial gives up.
- The Go relay's start line in vm mode names the address:
  `relay: listening on <relay address>: 53/udp 53/tcp 80/tcp 443/tcp 8300/tcp`.
  Container and host mode keep `relay: listening on :53/udp :80/tcp :443/tcp :8300/tcp`.
- No flag, config key, exit code or other message changes.

## Defaults and fallbacks

- **Changed:** the Go relay's bind address in vm mode, from every address to
  the relay's address (decision 6).
- **Relied on:** with no `build_link` in the claim, the vm-mode relay keeps
  the build interface's address (`startUnlinked`), and that is its bind
  address.
- **Relied on, unchanged:** container mode binds every address; host mode
  binds no kernel port; `-claim-addr` defaults to `:8301` (Go), and the
  appliance's is `<NAT_IP>:8301`.
- **Added:** the relay VM's upstream interface drops every new inbound flow
  but TCP 8301 (decision 5). Its build-side rules are unchanged.

## Security

The boundary is DRV-79's "another build": every Hyper-V relay VM sits on one
Internal NAT switch, and the relay's guest API has no authentication, so
another build's relay reached through one's own relay could end it, write
into its output or its ledger. Two layers close it, either one enough for the
path the problem names:

- the relay serves nothing at an address outside the build link, so a peer
  that reaches its upstream address finds no service (GUEST-57);
- the relay VM drops every new inbound flow on its upstream interface but the
  claim port, so a peer that sends to the build address through the upstream
  interface (Linux accepts it there), or to any port a later change opens,
  gets nothing.

The claim port stays reachable from the upstream side until the claim, as
before: it takes one claim, with the per-instance token, and then closes. The
build side's rules (8301 and ICMP dropped, 8300 accepted) are unchanged.
Still open, by the brief: no per-build credential on the control plane;
container mode's reach (build-link-container); vm-mode egress to the LAN and
metadata (relay-refuses-self-dial).

## Tests

- **Use case 1, two Hyper-V builds:** release testing (decision 12): the
  two-build case below is handed to `relay-release-image-driver-integration`.
  build-link-hyperv's DRV-83 case 2 also runs two builds on the shared NAT
  switch once the Hyper-V driver has moved.
- **Use case 2, the conformance case:** in buildwarden-relay's CI, the
  `conformance` job runs it against `relay-vm.toml` (relay-native, vm mode,
  the exec launcher); qualification runs it against both appliances, at
  release (decision 12). It is not in the smoke set. In buildwarden-specs' CI, the suite's own tests
  and `speccheck` (every requirement cited or listed). The builder's one run
  against the Go relay's `relay-vm.toml` (decision 10), named in the note.
- **Use case 3, the specifications:** GUEST-57 and the DRV-79 sentence, read
  at review against decisions 8 and 9.
- **The Go relay:** a test in `cmd/relay` or `relay/` that a vm-mode relay
  serves none of its ports at a local address other than its own, and still
  serves them at its own; the existing container- and host-mode tests pass
  unchanged.
- **The inits:** `driver/relayvm/init_test.go` checks the three NAT-side
  rules in `tools/relay-vm/init`, as it checks the script's other parts.

The item names no host (Jeff, q1.4 and the final design review). `tools/relay-vm/init` is
shared with the qemu and firecracker relays, but which startup script a relay
image uses is the relay's implementation choice: proving each platform's
image under a real driver is a release integration test, the idea
relay-release-image-driver-integration, not this item's.

**The two-build case, for `relay-release-image-driver-integration`** (not
run by this item: decision 12). On windows-hyperv, two builds at once on the shared NAT switch, the relay
boot disk built from the branch (`tools/relay-vm/hyperv`, the profile's
prepare step), the native session reading build B's relay NAT address from
the host (B's relay console line `init: nat-if=...`) and passing it to A, in
place of the guess from the NAT range an attacker would make (Jeff, q1.1):

1. B starts and waits (its script blocks on a marker), so it runs while A
   does. A, through its relay, sends `POST http://<B>:8300/v1/complete?code=97`,
   `POST http://<B>:8300/v1/output` with a marker body,
   `GET http://<B>:80/` with `Host: example.com`, `GET https://<B>/` and
   `GET http://<B>:53/`. Each is answered `502 upstream unreachable`, and
   A's ledger records each.
2. B is then released and completes with its own exit code, not 97; its
   output holds no marker, and its ledger holds no record of A's requests.
3. From the Windows host, on the NAT switch: TCP to B's relay NAT address on
   8300, 80, 443 and 53, a DNS query over UDP 53, and a ping, each get no
   reply within 5 s (timed out, not refused: the drop, not only the bind),
   while B runs; TCP 8301 after B's claim is refused (no listener).
4. Each build's own relay answers (DRV-83, case 1): both builds fetch an
   input through their relay, which their ledgers record, and complete.
