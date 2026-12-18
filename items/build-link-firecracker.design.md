# build-link-firecracker: design

The firecracker driver keeps the build-link guarantee (DRV-79) on every slot it builds on,
states its class and parts in its guide (DRV-81), checks each build's slot before the relay
VM boots and every part in `doctor` as root (DRV-82), and proves it natively with a
repeatable program (DRV-83). Read at the driver repository's
`origin/program/componentization` (86893d1) and buildwarden's (7b115eee).

## Decisions

1. **The brief's approach, unchanged.** "In the extracted repository, in this order:
   classify each configuration; fix the driver-side holes; the per-build check and
   doctor's parts; the docs (DRV-81); a repeatable native script for DRV-83 cases 1 to 4.
   buildwarden's docs/development/bootstrap.md mapping row names the class, as a second
   work entry. A per-build slot check after acquireSlot (sysctls, bridge ports, addresses,
   firewalld); doctor reads the chains and the table against setupSteps; it takes in
   firecracker-firewalld-refused (refuse only when wfc+u is not in the trusted zone),
   which then closes; cases 1 to 4 as a script under root, the firewalld case on Jeff's
   cloud Linux machine once its host is named."
2. **Both configurations are by configuration (DRV-80).** The driver has two: a disk-image
   build and a direct-boot build. Both put the build VM's only NIC on a slot that `warden
   setup` makes as root, that outlives builds and is reused by later ones, and whose
   upstream TAP holds an address of the host. No setting (`[vm] build_link`, `[vm] dns`,
   `--slots`) changes that, so the guide gives one class for both. Everything else on a
   build's paths is made for that build and gone at its teardown: both VMs, the relay's
   initrd, the disk path's rootfs copy and read-only seed, and the direct-boot initramfs.
   No VM has vsock, MMDS, an API socket or a shared directory, and its console is output
   the driver only reads.
3. **The parts and their names.** The guide, the errors and `doctor` use the same names.
   Slot `<i>`'s interfaces are `wfc<i>b`, `wfc<i>r`, `wfc<i>g` and `wfc<i>u`:

   | Part | Sound when | Seen by a build |
   |---|---|---|
   | `slot interfaces` | `wfc<i>b` is a bridge whose ports are exactly `wfc<i>r` and `wfc<i>g`; `wfc<i>u` is no bridge's port; the three TAPs belong to the build's user, and none is attached to a process before the build's VMs start | yes |
   | `slot sysctls` | the slot's sysctls and `net.ipv4.ip_forward` are as setup sets them | yes |
   | `slot addresses` | `wfc<i>b`, `wfc<i>r` and `wfc<i>g` have no address; `wfc<i>u` has exactly the slot's host address /30; none has an IPv6 address | yes |
   | `firewalld` | firewalld is not running, or it puts `wfc<i>u` in its `trusted` zone (decision 7) | when firewalld answers the build's user |
   | `slot rules` | the bridge table `warden_fc` and the `WARDEN-FC` chains hold exactly the rules setup makes for the slots present, in setup's order, and each jump is the first rule of its hook | no: only root reads them |

   Every expectation comes from setup's own list (`setupSteps` and the slot definitions):
   no second list is kept, so setup and the checks cannot drift apart.
4. **The per-build check** runs once per build, right after `acquireSlot` (and after it has
   killed a slot's recorded leftovers), before staging and before the relay VM boots. It
   checks the taken slot's parts a build can see, with the build's user's privileges, in
   the table's order (a sysctl that gives an interface an address is reported as the
   sysctl). The first unsound part refuses the build: a fixable error naming the part, the slot, what
   is wrong and the fix; the slot and the work directory are released, and nothing boots
   (DRV-54, first row). It says nothing of `slot rules`, nor of `firewalld` when firewalld
   refuses the user's query (DRV-82). It does not try another slot: a refusal names the
   unsound slot, so the outcome does not depend on which slot was free. The probe of `run`
   checks only what is no slot's: `net.ipv4.ip_forward`, as part `slot sysctls`.
5. **`doctor`** reports each part on its own line, for every slot this user owns, as sound
   or not; a failure names each unsound slot (the first, and how many). As root it also
   reads `slot rules`: it derives setup's rules from the slots present, their owner and
   the default route's interface and MTU, and compares them with `iptables -S`,
   `ip6tables -S` and the bridge table, as setup would make them. Without root it reports
   `slot rules` as not checked, never as sound. Any unsound part blocks it (DRV-25). The
   host firewall posture (the `FORWARD` policy, nftables forward chains that drop) stays
   its own line, as today: it is the host's routing, not a part of the build link. The
   privilege the guide names for `doctor` is root.
6. **Setup makes each slot exactly as decision 3 states, whatever it finds.** Today it
   verifies an existing interface only by its existence. It now also removes a port that
   is not the slot's from the bridge, flushes the addresses of `wfc<i>b`, `wfc<i>r` and
   `wfc<i>g`, and recreates a TAP that belongs to another user. So `sudo warden setup
   --driver firecracker` is the fix for every refusal but `firewalld`'s and an attached
   TAP's. Why: the docs say setup verifies, and a slot left with another user's TAPs today
   sends that user's builds back to a setup that changes nothing. `--slots N` leaves
   exactly N slots: setup deletes the interfaces of the slots numbered N and up that it
   finds, and its output says how many it removed (Jeff, q3), since a slot it left keeps
   its interfaces without its rules and builds still take it. Setup still refuses while
   a slot is in use, any slot it finds, so it never recreates or removes a TAP a build holds.
7. **firewalld is refused only when it does not trust the upstream TAPs**
   (firecracker-firewalld-refused, which this item closes). Setup, the per-build check and
   `doctor` ask firewalld itself which zone each upstream TAP is in (for setup, each slot
   it makes; for a build, its slot), so the answer is firewalld's own matching. The fix
   names the TAPs one by one, in a loop: today's `wfc+u` puts `+` mid-name, which no
   firewalld or iptables wildcard form covers, so it trusts no TAP. The fix ends by
   re-running setup, since a firewalld reload can remove the slot rules. Why accepting a
   trusted zone opens nothing: a drop in `WARDEN-FC` or `warden_fc` is final whatever
   another table accepts. The firewalld case runs on `linux-kvm`'s host,
   linux-amd64-tester1, where firewalld is installed for testing (Jeff, q1.1);
   `dist/build-link` brings firewalld up for that case and leaves it as it found it
   (decision 8).
8. **The native program** is the driver repository's own: `make build-link` builds
   `dist/build-link` from `tools/build-link/` (Go, Linux) and a static probe program for
   the guest, and `sudo dist/build-link` runs DRV-83's cases ("Tests") with `dist/warden`,
   running every build and `warden doctor` without sudo as the user who ran sudo. It breaks
   case 4's parts for real, as root, one at a time, and restores each before the next: what
   it added outside warden's own interfaces, tables and chains it removes, and `warden
   setup` with the slot count it found remakes the rest. It ends with `doctor` as root
   sound, and restores before it exits on an interrupt too. It refuses to start while any
   slot is in use (as setup does), with fewer than two slots, or without a sudo user.
   The other cases run with firewalld as the program finds it. For the firewalld case it
   starts firewalld if it is stopped, takes the slot's upstream TAP out of the trusted
   zone, applies the guide's fix as printed, and then puts the trusted zone's interfaces,
   runtime and permanent, and firewalld's running state back as it found them and re-runs
   setup. Where firewalld is not installed, that case is not run, and says so; the other
   cases still run.
9. **The guide** (`docs/driver.md`) gains "The build link" (DRV-81): the class of decision
   2 and why; what the host, another build and the build's paths are (decision 2); each
   part, what the per-build check checks of it and what it cannot see (`slot rules`, and
   `firewalld` where firewalld refuses the user); that `doctor` needs root; that a firewall
   reload or flush can remove the slot rules unseen by builds, so `sudo warden doctor`
   follows any firewall change; that the relay's upstream reaches what the host's uplink
   reaches, but the host and the other slots, and records what it fetches; the slots' rules
   themselves, moved from buildwarden's "Network Isolation" (the guide stops linking
   there); and the configurations natively validated, x86_64 Ubuntu 24.04 with iptables
   over nftables, both boot ways; on that host with firewalld running (its nftables
   backend), setup's and the per-build check's firewalld refusal, its fix and a build
   after it; the rest (iptables-legacy, firewalld's iptables backend, other
   distributions, WSL2) not natively validated. Its opening paragraph, "Setup" (the
   firewalld bullet, setup's repair, doctor's lines) and `docs/installation.md`'s firewalld sentence
   change with decisions 5 to 7. `tools/firecracker-vm/slots.sh` follows setup, as its
   header asks. `AGENTS.md`'s `linux-kvm` list gains the build-link case, with firewalld
   installed on the host (it need not run) for its firewalld case, and its
   comparison case lists the new differences from the linked copy (the per-build check,
   doctor's lines, setup's repair and firewalld check).
10. **buildwarden's rows.** The firecracker row of `docs/development/bootstrap.md`'s
    mapping says in its isolation cell: by configuration (DRV-80), the slot made by `warden
    setup`, its parts and checks in the driver's guide, linked. "Network Isolation"'s
    firecracker heading, "Topological Isolation", becomes "Isolation by Configuration", with
    one line linking the driver's guide; the rest of that section, and every other file of
    the frozen copy, stays.

## How it works

**buildwarden/buildwarden-driver-firecracker**, `feat/build-link-firecracker`:

```
probe: preflight (as today) + net.ipv4.ip_forward is 1
run:   preflight (as today)
       begin: build lock, acquireSlot (kills recorded leftovers, as today)
       check the build link of slot i (decision 4):
           slot interfaces, slot sysctls, slot addresses, firewalld (if firewalld answers)
           first unsound -> fixable "build link: <part>: slot <i>: ..."; release; failed
       stage, boot the relay, claim, boot the build (as today)
setup: checks (firewalld per decision 7); quiesce (as today);
       setupSteps, now also making each slot exact and removing the slots
       numbered N and up (decision 6)
doctor: as today, then one line per part over every owned slot; as root, slot rules
        compared with setupSteps; then host firewall posture
```

**buildwarden/buildwarden**, `feat/build-link-firecracker`: the two doc lines of decision 10.

**Merge order:** the driver repository's PR first, then buildwarden's, whose row links to
the guide's new section (Jeff, q1.2; the item's work entries carry it).

## What a user sees

- A build whose slot is unsound fails before the relay VM boots, and `warden` exits 1, as
  for any fixable error:

  ```
  [warden] ERROR: build link: <part>: slot <i>: <what is wrong>
    To fix: <the fix>
  ```

  | Part | What is wrong | The fix |
  |---|---|---|
  | `slot interfaces` | `wfc<i>b has port <name>` \| `wfc<i>r is not a port of wfc<i>b` (or `wfc<i>g`) \| `wfc<i>u is a port of <bridge>` \| `<tap> belongs to uid <n>, not <uid>` \| `<interface> is missing` | `sudo warden setup --driver firecracker (re-run it after a reboot)` |
  | `slot interfaces` | `<tap> is held by a process no build of this user records` | `stop the process that has <tap> open; warden clean --driver firecracker stops VMMs a build left` |
  | `slot sysctls` | `<key> is <v>, setup sets <w>` (and `and <n> more` when there are) | as the first row |
  | `slot addresses` | `<interface> has address <a>` \| `wfc<i>u has <addresses>, setup gives it <host>/30` | as the first row |
  | `firewalld` | `firewalld puts wfc<i>u in zone <z>, not trusted` | `put the slots' upstream TAPs in firewalld's trusted zone: for i in $(seq 0 <n-1>); do firewall-cmd --permanent --zone=trusted --add-interface=wfc${i}u; done && firewall-cmd --reload, then re-run sudo warden setup --driver firecracker` |

  A probe (`ip_forward` off) gives the `slot sysctls` row with no slot.
- `sudo warden setup --driver firecracker` refuses on firewalld only as the `firewalld`
  row says, for the first slot it would make that is not trusted, with the same fix; on a
  slot it finds wrong it now repairs it (decision 6). Its output is unchanged.
- `warden doctor --driver firecracker`: `ok    slot sysctls`, `ok    firewalld`, `ok
  bridge table and WARDEN-FC rules` and the `skip  rules and FORWARD policy (...)` line
  are replaced, after the slots' line, by:

  ```
  ok    build link: slot interfaces
  ok    build link: slot sysctls
  ok    build link: slot addresses
  ok    build link: firewalld
  ok    build link: slot rules
  ok    host firewall posture
  ```

  Without root the last two are `skip  build link: slot rules (reading them needs root:
  sudo warden doctor --driver firecracker)` and `skip  host firewall posture (reading it
  needs root: sudo warden doctor --driver firecracker)`; `firewalld` is `skip  build link:
  firewalld (firewalld does not let this user read its zones: sudo warden doctor --driver
  firecracker)` when it refuses the query. A `FAIL` line is followed, as today, by what is
  wrong (`slot <i>: ...`, and for `slot rules` `<table or chain>: <missing rule R | rule R
  setup does not make | <chain>'s jump is not the first rule of <table> <hook>>`, and how
  many more) and `to fix:` with the table's fix.
- The guide's new section and changed "Setup" (decision 9); `docs/installation.md`.
- In the repository: `make build-link`, then `sudo dist/build-link [-out <dir>]`: one line
  per case, `<case id> <what> : pass|fail|not run: <why>`, the evidence under `-out`
  (default `dist/build-link-evidence/<UTC time>/`, beside the binary, owned by the sudo
  user; Jeff, q2.1); exit 0 when every case
  passes, 1 when one fails, otherwise 2 when one was not run (firewalld not installed); a
  refusal to start (decision 8) is exit 2 with its reason.

## Defaults and fallbacks

- No setting, flag or key of the driver is added.
- Relied on: setup's list as the one source of every expectation (decision 3); the
  default route's interface and MTU for the rules `doctor` expects, as setup takes them;
  `systemctl is-active firewalld` for whether firewalld runs (no `systemctl` is not
  running, as today); firewalld's own answer for a TAP's zone; a query firewalld refuses
  to the build's user is a part the build cannot see, reported by `doctor` as `skip`.
- `dist/build-link`: `-out` as above; the slot count it restores is the count it found;
  the build user is `SUDO_USER`; firewalld's running state and the trusted zone's
  interfaces it restores are those it found; without `firewall-cmd`, the firewalld case
  is not run (exit 2), never passed.

## Security

The item is the build-link boundary (GLOBAL-06). Its posture after it:

- The slot rules and what they let through are unchanged: from the build VM only its relay
  answers, and the relay reaches neither the host nor another slot.
- Every build now checks its slot's interfaces, addresses, sysctls and firewalld zone
  before its VMs boot, and refuses on drift; a TAP another process holds is refused rather
  than shared. `doctor` as root compares every rule with setup's, where it checked only
  that the table and the jumps exist.
- Unseen by a build, and named in the guide: the slot rules, which a firewall reload or
  flush can remove; `doctor` as root reports it, and running it after a firewall change
  is the owner's (DRV-82).
- firewalld is accepted when it trusts the upstream TAPs: its accept opens nothing, since
  the drops of `WARDEN-FC` and `warden_fc` are final whatever another table accepts.
- Setup repairs a slot only while no slot is in use, as it reloads rules today.
- Left to `relay-refuses-self-dial` (out of scope): the relay's upstream reaches the LAN
  and metadata addresses the uplink reaches; what it fetches is recorded.

## Tests

In `make test` (CI on Linux, macOS, Windows): over the fake host, the per-build check's
verdict and exact message for each part, sound and each broken form of the table, from
recorded sysfs, procfs, `ip` and `firewall-cmd` outputs; the probe; setup's repair steps
and firewalld check; `doctor`'s lines with and without root and with firewalld refusing
the query; its rule comparison passing on rules as `setupSteps` makes them and failing on
a missing rule, an extra rule, a jump not first and another uplink, from recorded
`iptables -S` (legacy and nft) and `nft -j` output; and that a check's expectations come
from `setupSteps`. CI builds `dist/build-link`.

Native, `linux-kvm` on linux-amd64-tester1, with firewalld installed there for testing
(Jeff, q1.1), in the item's worktrees: `make build`, `make assets`, `make build-link`,
then `sudo dist/build-link`; every case with a disk-image build (`FROM ubuntu:24.04`) and
a direct-boot build. The evidence records firewalld's state as found, and a case not run
gives the step back with its reason. The privilege the cases need is root
through `sudo` for `dist/build-link`, provisioned once on the machine (S3); a session
without it gives the step back with the reason.

1. The relay answers: a build fetches over HTTPS and by HTTP, resolves a name, and posts
   an artifact; the ledger verifies and records the HTTPS and HTTP fetches, each as a
   complete channel, and the artifact. The ledger records no name lookups: the name is
   proved by the relay's answer alone (Jeff, q2.2).
2. Nothing else answers, from inside the build, with a second build running on another
   slot: the slot's and the other slot's host addresses and every address of the host's
   interfaces, on TCP 22, 53, 80, 443, 8300, 8301 and UDP 53; the other slot's relay
   address on each guest port; the build link's relay address on 8301 and on a port it
   does not serve; 169.254.169.254, a LAN address and a public address on a port the
   relay does not redirect; the host's IPv6 addresses; an ARP sweep of the segment and a
   raw frame of a foreign ethertype (only the relay's MAC answers). Through the relay: the
   host's addresses and the other slot's relay on 8300 each answer `502`, recorded in the
   ledger; the LAN address and 169.254.169.254 answer as the relay answers, recorded.
3. Nothing of another build is visible: a build writes markers in `/`, `/tmp`, `/var/tmp`
   and `/root`; the next build of the same image on the same slot sees none, and `warden
   image verify` finds the cached image unchanged; a build kept with `--keep-vms` leaves
   nothing a build on another slot sees.
4. Each part broken, one at a time, restored after: a dummy port on `wfc<i>b`, `wfc<i>r`
   off the bridge, an address on `wfc<i>b`, a second address on `wfc<i>u`, a process
   holding `wfc<i>g`, `disable_ipv6`, `rp_filter` and `arp_ignore` each changed, and
   `ip_forward` off (the probe too) refuse the build with their part's message, exit 1,
   no VM started and nothing left; an extra rule in `WARDEN-FC-FWD`, a rule inserted
   before a jump, and an extra rule in `warden_fc` make `sudo warden doctor` report `slot
   rules` and be blocked, and `warden doctor` without root report it `skip`; after each,
   setup restores and a build passes. With firewalld running (started for the case if
   it was stopped), the slot's upstream TAP out of the trusted zone makes setup refuse
   with the `firewalld` row, `sudo warden doctor` report `firewalld` unsound and be
   blocked, and the build refuse with the `firewalld` row, exit 1 and no VM started;
   where firewalld does not answer the build's user, the program records that, and
   expects instead the build not refused by its check and `warden doctor` to report
   `firewalld` `skip`. The fix, run as the guide prints it, makes setup, `sudo warden
   doctor` and a build pass; then firewalld and the trusted zone are as found, and a
   build passes.
