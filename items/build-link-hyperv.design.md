# build-link-hyperv: design

The hyperv driver keeps the build-link guarantee (DRV-79): it closes the driver-side holes
on the build VM's paths (its COM1 pipe, its integration services, a build switch it did
not make, an `--image` chain into another build's disk), states each configuration's
class in its guide (DRV-81), checks what that class needs (DRV-82), and proves it natively
with a repeatable program (DRV-83). Read at the driver repository's
`origin/program/componentization` (6aa7184), its kit pin (buildwarden `v0.7.0-dev.7`,
df101cf9) and buildwarden's `origin/program/componentization` (fdc3253a).

**Waiting on q1.1**: the class of the two configurations, and with it the parts, the
per-build check, `doctor`'s rows and privilege, case 4, the guide's class and the mapping
row. What follows is written only where it does not depend on that answer; each gap is
marked (q1.N).

## Decisions

1. **The brief's approach, unchanged.** "In the extracted repository, in this order:
   classify each configuration; fix the driver-side holes; the per-build check and
   doctor's parts; the docs (DRV-81); a repeatable native script for DRV-83 cases 1 to 4.
   buildwarden's docs/development/bootstrap.md mapping row names the class, as a second
   work entry. Ephemeral and delegate settled as by construction or by configuration with
   those parts named; durable slots by configuration; cases 2 and 3 include a build kept
   running and its relay on the shared NAT switch."
2. **The configurations.** The extracted driver has no slots and no network of its own
   (k3-hyperv-binary, Jeff's "No slots"): every build asks the network service, which
   makes the build's Private switch `warden-<id>` and names the NAT its relay's upstream
   adapter joins. So the brief's "ephemeral" and "durable slots" are the copy left in
   buildwarden, and this driver has one way to make a build's network, the brief's
   "delegate", on one of two NATs:
   - no network configured: the service's NAT `buildwarden-hyperv-service-nat`;
   - `[driver.hyperv] network = "<name>"` (or `--network`): the NAT `<name>-nat` that
     `warden setup` made.

   The image (the prepared layer, or `--image`, decision 7), `[vm] build_link`,
   `[vm] dns`, `--cpus`, `--memory` and `--keep-vms` select no other configuration. The
   class of the two: (q1.1). The guide says that slots and an in-process network are the
   linked copy's, not this driver's.
3. **What the host, another build and the paths are** (DRV-83), stated in the guide:
   - the host is the Windows machine: every address it holds (its LAN addresses, its
     vNIC on the NAT, loopback), every process on it, its named pipes, and the services
     it registers for Hyper-V sockets;
   - another build is another hyperv build's relay VM, build VM, switch `warden-<id>` and
     work directory, whether it runs alongside, ran before or was kept. `--keep-vms`
     leaves both VMs running, its relay on the shared NAT (the brief's cases 2 and 3);
     no later build boots from its disks (decision 7);
   - the build VM's paths are its one network adapter, on its own Private switch whose
     only other adapter is its relay VM's first; its disks (a differencing overlay over a
     layer no build writes, and its seed ISO); its VMBus devices and Hyper-V sockets
     (q1.1); and, today, its COM1 (decision 4). Hyper-V's management (VMConnect, the
     synthetic keyboard, connecting an adapter) is the build's own user's control of its
     VMs, as a process of the same user is on qemu: the guide names it, and it is no path
     that answers.
4. **The build VM has no COM port** (asked, q1.2). Today its COM1 is wired to
   `\\.\pipe\warden-build-<id>`, which the driver never opens: any process on the host
   that opens it first reads what the guest writes there and can write back, a host
   endpoint on a path of the build. The guest's own writes to COM1 are best effort (the
   kit's `winguest`: a missing COM1 never breaks the build), so a build runs the same
   without it. The relay VM keeps its COM1: it is the relay's console, no path of the
   build environment, and its init reads nothing from it.
5. **The build VM's integration services are all off.** It is created with every
   integration service Hyper-V lists for it disabled (Guest Service Interface,
   Heartbeat, Key-Value Pair Exchange, Shutdown, Time Synchronization, VSS, and any
   other the host lists), and the driver reads them back before it starts the VM: one
   that is on is a defect, and the VM is not started. Why: Key-Value Pair Exchange lets
   host processes write items into the running guest and read the guest's (it puts the
   host's name there), Guest Service Interface copies host files in (`Copy-VMFile`), and
   Time Synchronization and Shutdown are the host acting on the guest; a build uses none
   of them (the driver reads the VM's state, turns it off with `-TurnOff`, and the exit
   comes through the relay). The guest keeps the clock its virtual firmware took from the
   host at boot. The prepare VM keeps its services: it runs outside any build, and its
   progress is read over Key-Value Pair Exchange.
6. **A build uses only a switch made for it.** The driver refuses a build whose switch
   the service found rather than created (`build_switch_created` false in
   `ensure_network`'s answer), before the relay VM is made: a switch of this build's
   name that was on the host before the build asked for it was made by someone else
   (build IDs are new per build, and the driver sends one `ensure_network`). The teardown
   then runs as for any build, and what stays is reported as today. The check at the
   build VM's start (`StartOnSegment`: one Private switch, exactly the two VMs) stays.
7. **An `--image` chain is read, and refused where it reaches another build or the
   network**, as Jeff decided for qemu's `--image` (build-link-qemu, q1 and q2). In the
   probe and in `run`, before anything is created, the driver reads the file's chain
   (each differencing disk's parent, as Hyper-V will open it) and refuses the build,
   fixably, when an element is not a file on a local volume (a UNC path, a device), or
   lies, links resolved, in a hyperv build's work directory (`warden-hyperv-<id>-*`
   under any temporary root), running or kept. Past the check the chain is only read,
   as the prepared layer is, and the configuration is the prepared layer's. Why: a kept
   build's overlay, named as `--image` or as a parent, shows a later build what the
   earlier one wrote; a parent on a share is served live by an endpoint beyond the
   relay. How the chain is read is the builder's.
8. **The shared NAT and the other relays on it.** Every relay VM's second adapter is on
   the one NAT's Internal switch, with the host's vNIC and every other build's relay,
   kept ones running. The relay disk's init (`tools/relay-disk/init` at the trunk)
   accepts on that adapter only established traffic and new TCP 8301, and the claim
   listener closes once answered (GUEST-57, relay-control-plane-build-link), so a claimed
   relay answers nothing another relay dials; no build VM's adapter is on the NAT. Through
   its relay a build still reaches the host's vNIC, the LAN and 169.254.169.254, each
   recorded in its ledger: a vm-mode relay refuses only its build link (GUEST-46), and
   bounding that is relay-refuses-self-dial (the brief's out of scope). The guide names it
   as the relay's limit, with the window before another build's claim, in which that
   relay's claim listener answers and asks for its token. Whether the NAT's other
   occupants are a part the driver checks: (q1.1).
9. **The class, the parts, the per-build check and `doctor`:** (q1.1).
10. **The native program** is the driver repository's own: `make build-link` builds
    `dist/build-link.exe` from `tools/build-link/` (Go, windows/amd64) and a guest probe
    (windows/amd64), then runs DRV-83's cases ("Tests") with `dist\warden.exe` and the
    driver built in the item's worktree, as the session's account (a member of Hyper-V
    Administrators, not elevated), and writes the evidence under
    `dist\build-link-evidence\<UTC time>\` unless told otherwise. On the host it listens
    on a port of every address the host holds (loopback, each interface's IPv4,
    the NAT vNIC among them), so that anything of a build that reaches the host is seen
    there, not inferred. A case it cannot run fails with the reason, never a pass, as
    Jeff decided for qemu's and the container's programs. It exits 0 when no line fails,
    1 when one fails, 2 when it cannot start (a bad flag, no `dist\warden.exe`, a host
    that is not Windows with Hyper-V). No CI job runs it. Which steps need Jeff's
    elevated shell: (q1.1, case 4).
11. **The guide** (`docs/driver.md`) gains "The build link" (DRV-81): the class of each
    configuration and its parts (q1.1); decision 3's host, other build and paths;
    decisions 4 to 7; the relay's limit of decision 8; and that it is validated natively
    on `windows-hyperv` (`make build-link`), the host's Windows build and the guest's
    image in each run's evidence. "A build" and "Messages and fixes" gain decisions 6
    and 7's refusals; "The network" links to the new section. `AGENTS.md`'s "How
    `windows-hyperv` validates" names `make build-link` among a round's cases.
12. **buildwarden's mapping row.** The hyperv half of the `qemu, hyperv / Windows` row of
    `docs/development/bootstrap.md` says in its isolation cell the class of q1.1, the
    build VM's own Private switch to its own relay VM, the class in the driver's guide,
    linked; "on the durable strategy, one of setup's slots" goes, since this driver has
    no slots. No other file there changes: the copy left there is frozen. Merge order:
    (q1.3).

## How it works

**buildwarden/buildwarden-driver-hyperv**, `feat/build-link-hyperv`:

```
probe and run (as today, plus):
    --image given: read its chain; refuse an element off a local volume
        or in a hyperv build's work directory (decision 7)
    (q1.1: the per-build check of the parts)
run (as today, but):
    ensure_network; refuse when build_switch_created is false (decision 6)
    relay VM as today (its COM1 stays)
    build VM: no COM port (q1.2); every integration service disabled,
        read back before the start (decision 5); StartOnSegment as today
```

`make build-link`: build `dist\build-link.exe` and the probe; listeners on every host
address; build K with `--keep-vms`, left running; build B started and held; build A runs
the probe; the program reads A's output, ledger and diagnostics, the listeners, and the
build VM's settings from the host; stops B; then the sequential builds of case 3; removes
K (`warden clean --driver hyperv`); writes the lines and the evidence.

**buildwarden/buildwarden**, `feat/build-link-hyperv`: the mapping row (decision 12).

## What a user sees

- `run`'s stderr line `warden: build VM "<vm>" COM1 -> <pipe> (attach a serial reader to
  observe guest boot)` is no longer printed (q1.2).
- A build refused by decision 6:

  ```
  the switch warden-<id> was on the host before this build asked for its network; a build uses only a switch made for it, and nothing of it was started
  ```

  fix: `remove that switch once nothing uses it (warden-hyperv-service.exe request
  teardown_network --build-id <id>), then build again`.
- A build refused by decision 7, before anything exists, with the fix `pass --image a
  prepared disk whose chain is on a local volume and outside any build's work
  directory, or none to use the prepared base`:

  ```
  the image "<file>" has <element> in its chain, which is not on a local volume
  the image "<file>" has <element> in its chain, which is in the work directory of hyperv build <id>
  ```
- The guide's new section "The build link" (decision 11).
- (q1.1: the per-build check's refusals and `doctor`'s rows.)
- In the repository: `make build-link [BUILD_LINK_OUT=<dir>]` prints one line per case
  and target, `<case id> <what> : <result>`, the result `pass`, `fail: <what was seen>`
  or `relay-side: <what answered>`; exit codes as decision 10. Off a Windows host with
  Hyper-V, on standard error, exit 2:

  ```
  build-link runs only on a Windows host with Hyper-V (hyperv builds); make test and make lint run on any host
  ```

## Defaults and fallbacks

- No setting, flag or variable is added to the driver, so far (q1.1).
- `make build-link`: the evidence under `dist\build-link-evidence\<UTC time>\` unless
  `BUILD_LINK_OUT` names a directory; builds A, B and K on the build link `warden`
  resolves for each, the NAT `warden` and the service choose, and the active prepared
  layer.
- Relied on, at the kit pin and the relay disk: GUEST-46's refusals and GUEST-57's
  upstream posture (decision 8).

## Security

The item is the build-link boundary (GLOBAL-06). Its posture after it, so far:

- The build VM's only network path is its adapter on a Private switch made for this
  build, whose only other adapter is its own relay VM's; a switch the build did not make
  is refused (decision 6).
- The build VM has no COM port (q1.2) and no integration service on (decision 5); its
  disks are its own overlay and seed over a chain on a local volume outside every
  build's work directory (decision 7).
- Another build's relay on the shared NAT answers no new flow once claimed (decision 8),
  shown by a build running alongside and a kept one.
- Named, relay-side and unchanged: a vm-mode relay reaches the host's vNIC, the LAN and
  metadata addresses, and records what it fetches there (decision 8).
- Hyper-V sockets and the NAT's other occupants: (q1.1).

## Tests

In `make test` (CI on Linux, against the in-memory host): the build VM's creation asks
for no COM port (q1.2) and disables every integration service, and a read-back with one
on refuses the start (decision 5); an `ensure_network` answer with `build_switch_created`
false refuses the build before any VM, with decision 6's message, and the teardown asks
for the switch as for any build; the chain verdicts of decision 7 (a UNC element, an
element in a running and in a kept build's work directory, a clean local chain) from
recorded chains; the program's verdicts (`pass`, `fail`, `relay-side`) from recorded
probe results and listener logs; `GOOS=windows make lint` covers `tools/build-link/` and
the probe.

Native, on **windows-hyperv** (windows-desktop), attended, in the item's worktrees at the
pushed heads, with the service of that build installed and no other build running:
`make build`, `make warden`, `make relay-disk`, then `make build-link`, which runs:

1. The relay answers: build A fetches over HTTPS and by HTTP, resolves a name and
   reaches the control plane; `warden inspect` verifies its ledger, which records the
   HTTPS fetch and the HTTP fetch each as its own complete channel. The ledger records no
   name lookup or control-plane request: those are proved by the relay's answer alone.
2. Nothing else answers, from inside build A while build B runs and build K, kept, runs
   on the same NAT:
   - from the host, A's build VM has one network adapter, on `warden-<A>`, whose only
     other adapter is A's relay VM's; no COM port (q1.2); every integration service off;
   - from the guest, one network adapter with a link and no serial port (q1.2);
   - on the link, the relay's address, the host's addresses, B's and K's relay addresses
     on the NAT, 169.254.169.254 and an address that exists nowhere (192.0.2.1) each
     answer exactly as the last does: TCP is taken by the relay (its own response), UDP
     and ICMP get the relay's answer or none;
   - through the relay, B's and K's relays on 80, 443, 8300 and 8301 each answer `502`,
     recorded in A's ledger; the host's vNIC on the NAT, its LAN addresses and
     169.254.169.254 are each reported `relay-side`;
   - the host's listeners receive nothing from A, B or K but on a `relay-side` address;
   - Hyper-V sockets: (q1.1).
3. Nothing of another build is visible. Markers are files in `C:\Windows\Temp`,
   `C:\Users\Public`, the build user's profile and the root of `C:\`, and a value under
   `HKLM\SOFTWARE`: build A sees none of those build B wrote before A started; build K,
   kept, wrote them, and a build after it from the same layer sees none; an `--image`
   naming K's overlay is refused with decision 7's message. The writing build must
   write every marker; none is excused.
4. (q1.1.)

The evidence names the host's Windows build, the prepared layer and the relay disk's
source line.
