# relay-vm-footprint: design

Refs: kit, contract, suite and guide = buildwarden at `origin/program/componentization`
(2818fb36); `relay-release-forms` (FORM-12, FORM-38) and `relay-shape-linux-vm` (LINUXVM-11)
in buildwarden-specs at the same trunk; `hyperv-vm/v1` as relay-release-hyperv-disk designs it.

## Decisions

1. **The brief's approach, unchanged.** Two common driver keys join the driver contract beside
   `relay_source`: `relay_memory_mb` and `relay_cpus`, whole numbers, set in `[driver]` or, for
   one driver, in `[driver.<name>]`. Memory: the figure the relay release states for its image
   (`memory_mib`, 512 in v0.1.0-dev.3) is both the default and the floor. CPUs: the floor is 1
   and the default is one rule for every driver, held by the kit: 4, or half the CPUs the host
   has, rounded up, whichever is lower. A value below its floor is refused, never raised. The
   kit's relaysource returns the release's figure and holds the one check that every VM driver
   calls. A driver that runs its relay in a VM must list both keys.
2. **The unit is the mebibyte** and the TOML type `integer`, as `[vm] memory_mb` has them. Why:
   one meaning for `_mb` in one file.
3. **0 is a value below the floor, not "unset"**; so is a negative one. Unset is the key's
   absence. Why: the brief reads it so, and `relay_verify = ""` is refused the same way. `[vm]
   cpus = 0` keeps its own meaning; the guide says the two differ.
4. **The two keys are read and checked apart**: `[driver.<name>]` before `[driver]` for each,
   by the contract's precedence. Setting one leaves the other at its default.
5. **What needs no release is checked in the probe, the rest before anything starts.** Type,
   the floor of 1 and the driver's limits (Decision 6) are checked in `run`'s probe and by
   `doctor`; the release's figure is checked in `run`, once the release was read and before
   any VM starts. `doctor` downloads nothing. Why: DRV-C7, as far as it can be met.
6. **More than the host or the hypervisor can give is refused, never lowered**, for a set value
   and for a default alike. A driver gives the check the limits it knows, each with the name
   of what sets it; which limits, and their numbers, are each adopting item's. A count above
   the host's CPUs is refused only where the hypervisor refuses it (QEMU runs it). Why: a
   value cut to a limit would be a silent compensation; the message names the key to set.
7. **A release that states no memory for the entry the driver runs has no default**: with
   `relay_memory_mb` set the VM gets that, with a floor of 1; unset, the build is refused. Both
   VM shapes require the figure, so this is an own build of the relay, or a binary entry
   (`memory_mib` optional). Why: a number of the kit's own would be a guess.
8. **The kit returns `memory_mib` of the entry it resolved**, a shape's or a binary's, and takes
   the member to mean the same in every shape. One that is not a whole number of at least 1 is
   refused in the resolved entry and ignored in any other (FORM-16). A single-binary source
   states none.
9. **No flag and no variable.** Why: the brief asks for none, `--cpus` and `--memory` are the
   build VM's, and DRV-C9 allows no new variable.
10. **The contract changes within version 1**, which may still change before 1.0. The suite
    checks that a driver lists both keys or neither, and the values it must refuse in a
    probe. It cannot see whether a relay runs in a VM or what the VM got: that is in the
    table of what is not machine-checked, and each adopting item's native cases hold it.
11. **The CPUs the host has are the logical processors its system reports to the driver's
    process**, Go's `runtime.NumCPU`:
    - Linux: those the process may run on, its affinity mask (`taskset`, a cpuset). QEMU and
      Firecracker inherit the mask. A cgroup CPU quota is not counted.
    - macOS: `hw.ncpu`, performance and efficiency cores alike.
    - Windows: those of the process's affinity mask; the system's own count if that cannot
      be read.

    So 1 or 2 CPUs give a default of 1, 3 or 4 give 2, 5 or 6 give 3, and 7 or more give 4.
    **A host whose CPUs cannot be counted counts as having 1**, so the default is 1: Go returns
    1 there and does not say so, and no message does either. Why: one count on every system
    with no code of ours for each, and the build still runs, at the floor. A set `relay_cpus`
    does not depend on the count.
12. **No driver in this repository lists the keys**: the bundled copies are frozen and ignore
    them, as they do `relay_source`.

## How it works

One repository, buildwarden, one PR.

`specs/driver-contract/v1.md`:

- "The common keys of version 1" gains two rows, both "A whole number": `relay_memory_mb`, "The
  memory of the virtual machine the driver runs its relay in, in mebibytes. Unset, what the
  relay's release states for the entry the driver runs"; `relay_cpus`, "The processors of that
  machine. Unset, 4, or half the host's processors, rounded up, whichever is lower". Below the
  table: the host's processors are the logical ones its system reports to the driver's process,
  and count as 1 where it reports none. The sentence on who states a default excepts both keys
  beside `relay_verify`.
- "The relay" says which keys choose the relay and which size its machine, and that a driver
  whose relay runs in no virtual machine of its own (a container, a process) lists neither.
- **DRV-72** adds: a driver that runs that relay in a virtual machine it creates MUST list
  `relay_memory_mb` and `relay_cpus` too; no driver lists one without the other.
- **DRV-C15** covers the two keys, with the type integer.
- **DRV-C16**, new: a driver that lists them MUST refuse a value below 1 with a `fixable` error
  that names the file and the key, at the points DRV-C7 gives.
- **DRV-86**, new: the machine MUST get the memory set, or, unset, what the release states for
  the entry it runs, and the processors set, or, unset, the default this document gives. A
  driver MUST refuse, with a `fixable` error and before it starts anything of the release, a memory below
  the release's figure, a size its host or hypervisor cannot give, and an unset memory where
  the release states none. It MUST NOT raise or lower a value, a default included.
- The not-machine-checked table gains DRV-86, and DRV-72's row says the pairing is checked.

The three copies of the common keys follow (`driver/drivercmd`, `cmd/warden/drivercall.go`,
`conformance/driver/contract.go`; `specs/driver_tables_test.go` holds them to the table).

The kit:

```
drivercmd, resolving a command's settings (not reap, attach):
    relay_memory_mb, relay_cpus: Int settings; a value below 1 is refused (DRV-C16)
drivercmd, building describe:
    one of the two keys listed without the other is the driver's defect

relaysource.Get:
    the Relay it returns carries memory_mib of the entry it resolved, or "none stated"

relaysource's check of the relay VM's size (one function, called at both points):
    in:  the two values, each set or not, with where it was set
         the driver's name, for the fix that names its table
         the driver's limits: most CPUs, most memory, each with what sets it, or none
         the Relay, or none yet (the probe, doctor)
    out: memory in MiB and CPUs, or a FixableError
    CPUs   = set value, else the default;  1 <= CPUs <= limit
             default = min(4, host CPUs / 2 rounded up), counted by the kit (Decision 11)
    with no Relay: a set memory >= 1 and <= limit; an unset one is not judged
    with a Relay:  floor = its figure, or 1 when it states none
                   memory = set value, else the figure, else refused (Decision 7)
                   floor <= memory <= limit;  the floor is judged before the limit
```

The rule is a function of the count, so that a test gives it one; a driver passes neither a
count nor a default.

An adopting driver lists both keys for `run` and `doctor`; calls the check from its preflight
and `doctor` without a relay, and after `Get` with it; and boots the relay VM with what it returns. The names and the signature are the builder's.

The suite and its fake: the fake lists both keys for `run`, checks and echoes them as it does the
relay's three; the refusals of the relay's keys gain Decision 3's values, in `[driver]` and in
the driver's own table; a check that both or neither is listed, with a fault of the fake that
fails it.

## What a user sees

With the bundled drivers, nothing: they ignore both keys. With a driver that lists them:

- **`relay_memory_mb`** and **`relay_cpus`** under `[driver]` and `[driver.<name>]`, and in
  `describe` as `driver.relay_memory_mb` and `driver.relay_cpus`, type `integer`.
- **Refusals**, exit 1 as every fixable error, each through warden's `ERROR:` and `To fix:`.
  `<place>` is the file with the table and key, as `/home/ana/warden.toml [driver] relay_cpus`:

  | When | Message | To fix |
  |---|---|---|
  | wrong type | `<place>: want an integer, not a string` (the kit's, unchanged) | `set it to an integer` |
  | CPUs below 1 | `<place>: 0 is below the floor of 1, the fewest CPUs a relay VM runs with` | `set it to 1 or more, or remove it for the default` |
  | memory below 1 | `<place>: 0 is no amount of memory: it is in MiB, and at least what the relay release states` | `set it to at least what the relay release states, or remove it to use that` |
  | memory below the release's | `<place>: 256 MiB is below the floor of 512 MiB, which the relay release 0.1.0-dev.3 from <source> states for linux-vm/v1` | `set it to 512 or more, or remove it to use 512` |
  | a set value above a limit | `<place>: 64 is more than the 32 CPUs that <what sets it>` (memory: `the <n> MiB that ...`) | `set it to 32 or less` |
  | the default CPUs above a limit | `the default of 4 relay CPUs is more than the 2 that <what sets it>` | `set [driver.<name>] relay_cpus to 2` |
  | the release's figure above a limit | `the relay release <version> from <source> states 4096 MiB for linux-vm/v1, more than the 2048 MiB that <what sets it>` | `use a host that has the memory, or set relay_source to a release that needs less` |
  | none stated, none set | `the relay release from <source> states no memory for <entry>, and relay_memory_mb is not set` | `set [driver.<name>] relay_memory_mb to the MiB that relay needs` |
  | a figure that is none | `the relay release's manifest <manifest> (relay_source <where>): gives linux-vm/v1 a memory_mib that is not a whole number of at least 1` | the kit's for a bad manifest |

  A release with no version (a single binary) is named by its source alone. A set memory above
  the limit when the floor is above it too gets the release's row.
- **An older `warden`** refuses a driver that lists the keys, with its message of today
  (`driver.relay_cpus is not a common key of contract version 1`): the driver's guide names the
  warden it needs, and the drivers' own `make build` builds one from the kit pin.
- **Docs in the same change**: `guide/configuration.md` (the full reference's `[driver]`, with
  both keys commented out as examples; "Driver settings"; a section "The relay VM's size" with
  the defaults, how the host's CPUs are counted, the floors, units, that 0 is refused, that
  `[vm]` sizes the build VM, and that no
  bundled driver and no container driver reads them) and `contributing/structure.md`'s line on
  `driver/relaysource/`.

## Defaults and fallbacks

- `relay_memory_mb`: the release's figure for the entry that runs. No figure: no default, the
  build is refused (Decision 7).
- `relay_cpus`: 4, or half the host's CPUs, rounded up, whichever is lower: the kit's, the same
  for every driver. No driver has one of its own.
- The host's CPUs, where the system gives no count: 1, so a default of 1 (Decision 11).
- Floors: the release's figure (1 where it states none), and 1 CPU. Neither has an override.
- Nothing is raised, lowered or tried next.

## Security

No boundary moves: the size changes neither what a build reaches nor what the relay records.
Both values come from the operator's file and the release the operator configured; the build
sets neither. A release that states a huge figure ends in a refusal or in the hypervisor's own,
since nothing is given past a driver's limit.

## Tests

- **Unit, `driver/relaysource`**: `Get` returns the figure for `linux-vm/v1`, for `hyperv-vm/v1`,
  for a binary entry with and without one, and none for a single binary; a malformed figure
  refused in the resolved entry and ignored in another. The check, as a table: nothing set; each
  value set at, above and below its floor; a release that states 1024 with nothing set; each
  limit against a set value, the default CPUs and the release's figure; none stated, set and
  unset; no relay yet. The default CPUs for a host of 1 to 8 CPUs and of 64: 1, 1, 2, 2, 3, 3,
  4, 4 and 4; with nothing set, the check gives the rule's value for `runtime.NumCPU`; a set
  value above the default stands. Every message and fix above, exactly.
- **Unit, `driver/drivercmd`**: both keys from `[driver]`, from `[driver.<name>]` and from both,
  each apart; 0, a negative number and a string refused in `run`'s probe and in `doctor`, not in
  `reap`; `describe` lists both; one without the other is a defect.
- **`cmd/warden`**: a `describe` with the two keys is accepted, and one that lists an override
  form is refused. **`specs`**: the tables test covers the copies.
- **The suite's self-test**: the fake passes; it fails under `accept-any-relay-value` for the new
  values and under the new fault.
- **The use cases in a real VM** are the adopting items': none of this repository's drivers
  boots the relay's release.
- **Gates**: `make lint`, also with `GOOS=darwin` and `GOOS=windows`, and `make test`.
- **`macos-any`**, which the profile requires: the commands of `testing.md`, "macOS", each
  exiting 0.
