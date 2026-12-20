# build-link-container: design

The container driver keeps the build-link guarantee (DRV-79) in every configuration it
accepts, states each configuration's class and parts in its guide (DRV-81), checks each
build's parts before the build container starts and reports them in `doctor` (DRV-82), and
proves it natively with a repeatable script (DRV-83). Read at the driver repository's
`origin/program/componentization` (f378de3) and buildwarden's (7b115eee).

## Decisions

1. **The brief's approach, unchanged.** "In the extracted repository, in this order:
   classify each configuration; fix the driver-side holes; the per-build check and
   doctor's parts; the docs (DRV-81); a repeatable native script for DRV-83 cases 1 to 4.
   buildwarden's docs/development/bootstrap.md mapping row names the class, as a second
   work entry. Also: reach between bridges is left to each runtime and becomes a checked
   part; remote engines are refused; shell mode (attach) is covered; the Linux runtime
   cases go to Jeff's cloud Linux machine once its host is named."
2. **Every configuration is by configuration (DRV-80).** A configuration is a runtime on
   a host system: finch on macOS, Windows (its VM) and Linux; docker as Docker Desktop
   (macOS, Windows) and on Linux (rootful, rootless); podman as podman machine (macOS,
   Windows) and on Linux (rootful, rootless). In each, the build's network is a bridge the
   runtime makes on its host, whose gateway is an address of that host, and DRV-79 holds
   because of the rules in the build's and the relay's namespaces and the runtime's
   settings. No setting changes the class, so the guide gives one class for all.
3. **A remote engine is refused.** The engine is local when the runtime reaches it by a
   unix socket or a named pipe, or by ssh or tcp to a loopback address (podman machine's
   connection, a VM on this machine); anything else is remote. The endpoint is the one the
   runtime itself resolves: docker from `DOCKER_HOST`, else `DOCKER_CONTEXT` or the
   current context; podman from `CONTAINER_HOST` or `CONTAINER_CONNECTION`, else its
   default connection; finch is always local. Why: the build link's host parts would be
   another machine's, which nothing here checks. `run` (its probe included) and `doctor`
   check it; `clean`, `reap` and `attach` do not, so leftovers on a remote engine can
   still be removed.
4. **The build container gives up raw networking.** It is created with `--cap-drop
   NET_RAW` and `--security-opt no-new-privileges`, and stays unprivileged, in the
   holder's network namespace and its own PID, IPC and UTS namespaces, with no mount but
   its image's own anonymous volumes and no device the driver adds. Why: a packet socket
   (`NET_RAW`) bypasses netfilter. No-new-privileges costs builds nothing: the script runs
   as root (`USER` is refused in translation). `attach`'s exec adds no capability and no
   privilege.
5. **No IPv6 in the build's and the relay's namespaces.** IPv6 is disabled on every
   interface there, and ip6tables drops every packet, both in place before the build
   container exists; the build network is created with IPv6 off. Why: today a link-local
   address reaches the gateway, which no rule covers.
6. **The build namespace's filter**, applied by the sidecar as today, before the build
   container exists:
   - every rule the runtime put in the namespace is removed, in both netfilter backends
     (legacy and nftables): docker's DNS redirection today survives in nftables;
   - nat: UDP and TCP 53, TCP 80 and TCP 443 to any address go to the relay, as today;
   - outbound: loopback except 127.0.0.11 (docker's resolver, on every port); the relay
     on UDP 53 and TCP 53, 80, 443 and 8300 alone (not 8301, the claim port, nor any
     other); replies of connections the build opened; everything else dropped;
   - inbound: loopback and replies of connections the build opened; everything else
     dropped, so nothing from the host or another network reaches the build unasked.
7. **The relay's egress is bounded** (GUEST-46 makes it the driver's in container mode).
   The sidecar applies, in the relay container's namespace, right after it starts and
   before `relay-started`: loopback, replies, and UDP and TCP 53 to each nameserver of
   the relay container's `resolv.conf` (the relay's own name resolution) are accepted;
   new connections to the addresses GUEST-46 refuses for a host-mode relay (loopback
   elsewhere, unspecified, RFC 1918, link-local unicast, 224.0.0.0/24,
   169.254.169.254, 100.100.100.200) and to 100.64.87.0/24 (every build's block: its
   gateways are the host's, its other addresses other builds') are dropped; the rest is
   accepted. Why: the relay then reaches what a host-mode relay reaches, and neither the
   host nor another build's relay (the case `relay-control-plane-build-link` closed for
   vm mode). What reaches the relay from other networks is the runtime's (decision 8).
8. **The parts and their names**, used alike in the guide, the errors and `doctor`:

   | Part | Sound when |
   |---|---|
   | `engine` | local (decision 3) |
   | `build network` | `warden-<id>` is a bridge with exactly the build's /29, no IPv6, and no member but the build's holder and relay |
   | `build namespace` | the holder's namespace has exactly decision 6's rules in both backends, and IPv6 off and dropped (decision 5) |
   | `build container` | created as decision 4 says, whatever the runtime's defaults add (podman's `containers.conf` can add mounts, devices and capabilities) |
   | `relay namespace` | the relay's namespace has exactly decision 7's rules, and IPv6 off and dropped |

   **Reach between bridges is left to each runtime, and is not a part** (Jeff, q1.1). DRV-79
   holds without it: decisions 6 and 7 keep the build and its relay from every other
   network. What it still decides is whether a container of the runtime that is not a
   build (an operator's other workload) reaches this build's relay on its guest ports,
   and what such a container sends there the relay takes as the build's. docker isolates
   bridges by default, finch through nerdctl's isolation plugin, podman only for a network
   created with its `isolate` option. The driver neither changes nor checks it: the rules
   in force are in each runtime's firewall, inside its VM on macOS and Windows, in a form
   each version changes, and proving them would cost more than the gap. The guide names
   it (decision 12).

9. **The per-build check** runs once, after the build container is created and before it
   starts, and checks each part above. The build's privilege is the runtime's engine,
   through which it already runs the privileged sidecar, so it sees every part. The
   namespaces are read with the sidecar image, read-only, as they were written; the
   network and the container through the runtime's inspect. The first part found unsound
   refuses the build: a fixable error naming it, the build container never starts, and
   everything is torn down (DRV-54, fourth row; `engine`, from the probe, the first row).
   The probe of `run` checks `engine` alone: the others are made per build.
10. **`doctor`** prints one line per part after the runtime's line: `engine` as sound or
    not; each part made per build as checked by each build, never as sound. The privilege
    the guide names for it is a build's own: access to the runtime's engine. An unsound
    part blocks it (DRV-25).
11. **The native script** is the driver repository's own: `make build-link` runs a Go
    program under `tools/build-link/` (portable to macOS, Windows and Linux), which drives
    `dist/warden` with the driver, gives the build a static probe program of the
    repository as a context file, runs DRV-83's cases ("Tests") and writes the evidence.
    Each broken part of case 4 comes from a driver built with the test-only build tag
    `buildlinkfault`, whose `WARDEN_BUILDLINK_FAULT=<fault>` breaks one part just before
    the check; a binary built without the tag has no such switch. Why: breaking a part
    for real would change the machine's runtime settings, which a native session must not.
12. **The guide** (`docs/guide.md`) gains "The build link" (DRV-81): the configurations
    of decision 2 and their class; each part, what the per-build check checks of it,
    that it sees every part, and that `doctor` needs only a build's privilege, the
    runtime's engine; reach between bridges as decision 8 states it, with each runtime's
    behaviour, as left to the runtime and its operator; the configurations natively
    validated, finch on macOS, podman machine on Windows, and docker and podman on Linux,
    rootful and rootless (Jeff, q1.2, q1.3), and the rest (Docker Desktop, podman machine
    on macOS, finch on Windows and on Linux) as not natively validated. "How It Works"
    and the remote-daemon bullet of "Choosing the runtime" are corrected. `docs/how-it-works.md` gets the new flow (FLOW-15).
13. **buildwarden's mapping row** (`docs/development/bootstrap.md`, the container row's
    isolation cell) says: by configuration (DRV-80), its parts and checks in the driver's
    guide, linked. No other file there changes: the copy left there is frozen.

## How it works

**buildwarden/buildwarden-driver-container**, `feat/build-link-container`:

```
probe of run, run, doctor: resolve the runtime (as today), then
    engine := the endpoint the runtime resolves (decision 3)
    remote -> fixable "build link: engine" error; nothing is created
setup (as today); the build network is created as a bridge on the /29, IPv6 off
start the relay container (as today)
isolate the relay: run --rm --privileged <netns image> --network container:<relay>
    IPv6 off, ip6tables drop; decision 7's rules
report relay-started; the claim (as today)
holder (as today, IPv6 off)
isolate the build: the sidecar in the holder's namespace, decisions 5 and 6
create the build container (as today) + --cap-drop NET_RAW
                                        --security-opt no-new-privileges
check the build link (decision 9):
    engine, build network, build namespace, build container, relay namespace
    the first unsound -> fixable error naming the part; teardown; no start
start the build container (as today); shell mode: the same, held, then attach
doctor: the runtime's line (as today); a line per part (decision 10)
```

**buildwarden/buildwarden**, `feat/build-link-container`: the mapping row (decision 13).

**Merge order:** the driver repository's PR first, then buildwarden's, whose row links to
the guide's new section (Jeff, q1.4).

## What a user sees

- A build or shell whose build link is unsound fails before the build container starts,
  and `warden` exits 1, as for any fixable error:

  ```
  [warden] ERROR: build link: <part>: <what is wrong>
    To fix: <the fix>
  ```

  | Part | What is wrong | The fix |
  |---|---|---|
  | `engine` | `the <runtime> engine is at <endpoint> (<where it came from>), not on this machine` | `use an engine on this machine: <unset the variable, or the runtime's command to select a local context or connection>` |
  | `build network` | `network warden-<id> has <IPv6 enabled \| subnet <s> \| member <name>>` | for IPv6 and the subnet, `the runtime changed what warden asked for; check its network defaults`; for a member, `remove <name> from the network; warden clean removes a build's leftovers` |
  | `build namespace`, `relay namespace` | `<the namespace> has <a rule warden did not add: <rule> \| IPv6 enabled>` | `stop what adds rules to containers' namespaces; warden doctor checks the runtime` |
  | `build container` | `the runtime created warden-build-<id> with <capability NET_RAW \| mount <src> on <dst> \| device <d> \| <ns> namespace shared \| privileged \| no-new-privileges off>` | `remove the runtime default that adds it (podman: containers.conf, [containers])` |

  The `engine` error comes from the probe: no output directory exists yet.
- `warden doctor` adds, after `container runtime: <rt>` and before `ok`:

  ```
  build link: engine: sound (<endpoint>)
  build link: build network: made by each build and checked before it starts
  build link: build namespace: made by each build and checked before it starts
  build link: build container: made by each build and checked before it starts
  build link: relay namespace: made by each build and checked before it starts
  ```

  A remote engine blocks it with the error above.
- The guide's "Choosing the runtime": `DOCKER_CONTEXT` and `CONTAINER_HOST` select a
  local context or connection; a remote daemon is refused. The new section of decision 12.
- In the repository: `make build-link [RUNTIME=<finch|docker|podman>]
  [BUILD_LINK_OUT=<dir>]`, the one command: one line per case, `<case id> <what> :
  pass|fail|not run (<why>; <why it may be skipped>)`, the evidence under
  `BUILD_LINK_OUT` (default `dist/build-link/<UTC time>/`). A case not run passes only
  when the platform cannot run it by its nature, as the tool writes down (finch:
  `4-engine`; Windows: `1s` and `2s`, with no `script(1)`), or when
  `BUILD_LINK_ALLOW_SKIP` names it, CI's job's one explicit list of the cases it may
  skip (a name that is no case stops the run); any other case not run fails, so a
  native host that lacks what a case needs fails it. The program exits 0 when no case
  fails (allowed skips included), 1 when one fails, 2 when it cannot start; `make
  build-link` exits 0, or make's 2 on any failure, its `Error <code>` line naming the
  program's code (Jeff, q2 and q3).

## Defaults and fallbacks

- No setting, flag or variable of the driver is added; the product binary has no fault
  switch (decision 11). `make build-link` alone reads `BUILD_LINK_ALLOW_SKIP`, unset
  by default, which skips nothing (Jeff, q3).
- Relied on: the endpoint each runtime resolves for its engine (decision 3); the runtime's
  default capability set, less `NET_RAW`; the resolver the runtime gives the relay
  container, reached on port 53 alone (decision 7).
- `make build-link`: `RUNTIME` unset is detection, as a build's; `BUILD_LINK_OUT` as above.

## Security

The item is the build-link boundary (GLOBAL-06). Its posture after it:

- From the build's namespace only the relay's guest ports and the build's own loopback
  answer; no raw socket bypasses the filter; no IPv6 path exists; docker's resolver is
  gone; the claim port is unreachable.
- The relay reaches what a host-mode relay reaches (GUEST-46), never the host's bridge
  addresses or another build's block; it resolves names through the runtime's resolver
  on port 53 alone.
- What the sidecar runs is still the trusted image, by digest in a release; it now also
  runs in the relay's namespace, and reads both namespaces for the check.
- Each part is checked at every build before the build container starts; `doctor` needs
  no privilege a build lacks.
- Left to the runtime, unchecked (Jeff, q1.1): whether a container of the runtime that is
  not a build reaches a build's relay on its guest ports (decision 8). It reaches neither
  the build nor, through the relay, anything a build could not; what it sends there the
  relay records as the build's. The guide says so, and which runtimes isolate bridges.
- Remote engines, whose host parts nothing here could check, are refused.

## Tests

In `make test` (CI on Linux, macOS, Windows): the engine endpoint's classification for
each form of decision 3, from fake runtimes; the arguments of the holder, the sidecar
runs and the build container (decisions 4 to 7); the check's verdict and exact message for
each part, sound and broken, from recorded inspect and rule dumps; `doctor`'s lines; the
probe refusing a remote engine before anything is created. CI's Docker job runs `make
build-link` on Linux with docker (rootful), with case 4's faults, its
`BUILD_LINK_ALLOW_SKIP` empty: every case runs there.

Native, in the item's worktrees, `make build`, `make warden`, then `make build-link`
with the host's runtime; every case in build mode, and cases 1 and 2 also in shell mode
under `script(1)` where the machine has it:

1. The relay answers: a build fetches over HTTPS and by HTTP, resolves a name, and
   reaches the control plane; the ledger verifies and records each.
2. Nothing else answers, from inside the build, with a second build running: the
   gateway and every address of the host the runtime shows (its VM's and this machine's)
   on TCP 22, 53, 80, 443, 2375, 8301 and UDP 53; 127.0.0.11 on 53 and on its
   listener's port; the relay on 8301 and on a port it does not serve; the second build's
   relay and build addresses on every guest port; 169.254.169.254 and a LAN address; a
   public address on a port the nat does not redirect; IPv6 (the gateway's and the
   relay's link-local addresses); a packet socket and a raw socket, refused. Through the relay:
   the gateway, a LAN address, 169.254.169.254, 100.100.100.200 and the second build's
   relay on 8300 each answer `502`, recorded in the ledger.
3. Nothing of another build is visible: a build writes markers in `/`, `/tmp`, `/work`
   and an image `VOLUME`; the next build of the same base image, on the same /29, sees
   none.
4. Each part broken by a fault (decision 11) refuses the build with its part's message,
   exit 1, the build container never started and nothing left: IPv6 on the network, a
   stray member, an extra rule in each namespace, IPv6 left on in each, docker's
   resolver rules left, `NET_RAW` kept, a host mount; `DOCKER_HOST` or `CONTAINER_HOST`
   naming a remote host refuses the probe before any output directory exists and blocks
   `doctor`.

- **macos-finch**: finch on macOS, its VM running.
- **container-any** (Jeff, q1.3): on macbook, finch; on windows-desktop, podman machine,
  where the shell-mode cases are expected skips (no `script(1)`) and pass (Jeff, q3).
- **linux-any** (Jeff, q1.2), on linux-amd64-tester1: four runs, docker rootful, docker
  rootless, podman rootful and podman rootless, each naming its configuration in the
  evidence.
