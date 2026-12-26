# driver-statement: design

## Decisions

1. **`describe` gives the statement of the approved registry design**, "What a driver states":
   `spec_version`, `host`, `guests` and `external` are added at the top level; `contract`,
   `capabilities.guest_os` and `capabilities.vm` are removed. It is the brief's approach.
2. **Version 1 of the driver contract changes in place**, its document first (DRV-36, DRV-37, the
   field table, the schema and its copy in `cmd/warden`). It is marked unstable.
3. **Only `describe` changes.** Messages, requests and `driver.json` keep `contract`, the one
   version in use, and `start.guest_os` keeps its OS name.
4. **`spec_version`, `host` and `guests` are required; `external` is optional.** Their forms are
   the registry specification's (REG-15 to REG-17, REG-19 to REG-21), so that an entry can be made
   from `describe` unchanged.
5. **The kit fills `spec_version` and `host`**, the host from the platform the driver is built
   for. A driver gives `Guests` and, when it needs any, `External`. The kit refuses to describe a
   driver whose guests are empty, repeated or not written in full, or whose external names or URL
   break those forms, as it refuses its other wrong declarations.
6. **What `warden` read from the old fields it derives from `guests`**: the guest OS values are the
   guests' systems, in order, each once; the first is the default; a driver is a VM driver when one
   of its guests is a `vm:`. Nothing else in `warden` changes: it does not act on `host` or
   `external` until driver-selection.
7. **`capabilities.containerfile` stays** until the explicit build input lands.
8. **The frozen copies change in their declarations only**, because they compile against the kit:
   the rows of the linked drivers, and the two in-tree binaries (container, vz).

What each driver of this item states, with `<arch>` the host's:

| Driver | Guests, in order | External programs |
|---|---|---|
| qemu | `vm:linux/<arch>`, `vm:windows/<arch>` | the `qemu-system-*` it runs on that host, and `qemu-img` |
| container | `container:linux/<arch>` | none stated: it takes any of finch, podman and docker until it is split |

qemu's `external.instructions` is the URL of its installation page on its repository's `main`. The
page is there once the program lands.

The copies state what they run today: qemu as above; hyperv its two guests, firecracker its Linux
guest, each with the host's architecture; vz `vm:darwin/arm64`; container as above. A copy states
no `external`: the driver's own repository does.

## How it works

1. The kit's PR: the contract document and schema, the kit, `warden`, the conformance suite with
   its fake driver, and the copies.
2. The container and qemu PRs pin the kit at that PR's commit and give their statements. They merge
   after it.

A `warden` with this change refuses a driver without it, and the reverse. Every driver is built and
tested with the `warden` it pins, so each works at its own pin. Until its own item merges, a vz,
Firecracker or Hyper-V driver from its repository does not run under the kit trunk's `warden`,
which still has their copies.

## What a user sees

- Running a driver built before this change is refused, as DRV-38 has it for any describe that does
  not match: the error names the driver's file and the missing field, `spec_version`.
- `--guest-os`, its values and its messages are unchanged.
- Someone writing a driver finds the new fields in the contract document and the drivers guide.

## Defaults and fallbacks

None added. The guest OS used when none is asked for is still the driver's first.

## Security

None. `describe` has no side effects and nothing acts on the new fields yet.

## Tests

- The kit's: each refusal of Decision 5, and `host` as the build's platform.
- `warden`'s: the derived values of Decision 6 for a VM driver, a container driver and one with
  both kinds; the refusal of a describe with the old fields.
- The conformance suite: the new fields' forms, and that `host` is the platform the suite runs the
  driver on. Its qualification tier runs once for each guest system, as before.
- The schema against every example in the contract document, and the two schema copies alike.
- Native, each in the driver's repository at the item's head: `macos-qemu` and `linux-kvm` run
  `make driver-conformance` and one Linux build with qemu; `container-any` runs the same with the
  container driver. On each, `describe`'s output is kept as evidence.
