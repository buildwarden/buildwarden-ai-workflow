# hyperv-service: the Hyper-V privileged service as its own binary, with protocol 3, design

The Hyper-V driver's privileged helper becomes `warden-hyperv-service.exe`, a package and a
Windows-only binary in buildwarden/buildwarden-driver-hyperv, with a new interface, protocol
3: the service takes a validated build ID and derives every name itself. The item also adopts
that repository for the loop, since nothing can be built there otherwise. Nothing in
buildwarden/buildwarden changes.

Each decision is marked: **[Jeff]** is the brief, the note's "Decided by Jeff" or his
answer in the design sitting; **[mine]** is decided without Jeff, and "shown to Jeff" on one
means he was shown it in the sitting and did not object.

What is read and what is inferred. Claims about today's code cite buildwarden/buildwarden at
its program trunk (a3af4695) as `path:line`, and were read; go-winio is cited at v0.6.2 and
`golang.org/x/sys` at v0.47.0, the versions that `go.mod` has, and were read. Claims about
the loop cite buildwarden/buildwarden-ai-workflow. Nothing was run on Windows: every
statement about how Windows, the service control manager, PowerShell, WinNAT, Hyper-V or a
named pipe behaves is inferred from that code, from the libraries or from memory of the
documentation. Where a decision rests on one, it says "(inferred, N<k>)", and N<k> is a case
of the native round or of Windows CI (Tests, "Unknowns").

## Decisions

1. **[Jeff]** The brief's approach. "In buildwarden/buildwarden-driver-hyperv, as its own
   package and its own Windows-only binary, warden-hyperv-service.exe. Protocol 3: the request
   carries an operation, a validated build ID and, optionally, the durable network name held
   to a strict pattern; the service derives every other name from the build ID and owns the
   address constants; the response carries what it read back from the host; unknown fields and
   oversized requests are refused; teardown refuses a switch that still has a VM attached and
   reports what it removed. It has its own service name, BuildWardenHyperVService, and its own
   pipe, \\.\pipe\buildwarden-hyperv-service, so it sits beside the old service that the
   frozen linked driver in buildwarden/buildwarden uses. The item adopts the repository, since
   nothing can be built there otherwise: a Go module, a loop profile, a Windows CI job, a
   rewritten AGENTS.md, and removal of the old-loop files. The service releases under its own
   tag prefix, service/v*, apart from the driver's. With no driver there yet, its clients are
   its own tests and a small command in the service binary that sends one request, which the
   native round uses. Installing a service needs an elevated shell, so the windows-hyperv
   round is attended." Jeff amended one sentence of it in the design sitting: for "the
   service derives every other name from the build ID", the service "derives every
   per-build name from the build ID, and owns one constant NAT name" (decision 17).

### The repository

2. **[mine]** The module is `github.com/buildwarden/buildwarden-driver-hyperv`, `go 1.26.3`
   as buildwarden/buildwarden's `go.mod:3`. Its only dependencies are `golang.org/x/sys` and
   `github.com/Microsoft/go-winio`, at the versions that `go.mod` has (`:12`, `:22`). The
   service imports nothing of the kit (`github.com/buildwarden/buildwarden`): it is the part
   meant to change rarely, and the kit is the part that changes. Its errors are its own type,
   which carries a fix.
3. **[Jeff]** Nothing is importable from outside the module ("drivers are standalone
   binaries, not importable Go modules"): every package is under `internal/`. **[mine]** The
   layout:
   - `internal/service/protocol`: the wire types, the version, the patterns, the size caps
     and the strict decoder and encoder. No build tag; compiles and is tested on any OS.
   - `internal/service/client`: one round trip over a connection (any OS), and the dial of
     the pipe with its checks (Windows only; decision 27). The `request` command and
     `install` use it.
   - `internal/service`: the server. The handler, the derivation of names, the operations
     and the interface to the host are untagged and tested on any OS against an in-memory
     host. The Windows files hold the only code that listens on the pipe, talks to the
     service control manager, writes the event log or starts PowerShell.
   - `cmd/warden-hyperv-service`: package `main`, every file `//go:build windows`, so `go
     build ./...` and `go test ./...` on Linux and macOS pass over it.
   - `specs/hyperv-service/v3.md`: the protocol (decision 33). `docs/service.md`: what a
     user needs (decision 34).
   The client package does not import the server package. Which file holds what inside a
   package is the builder's.
4. **[mine]** No code is moved out of buildwarden/buildwarden and none there is edited
   (`out_of_scope`). What the service needs is written in this repository, from today's
   `driver/hyperv/service.go`, `service_windows.go`, `ensurenet.go`, `natread.go` and
   `psoutput.go` where they serve.

### Protocol 3: the request and the response

5. **[Jeff]** The version is the integer 3. Versions 1 and 2 are the linked service's
   (`driver/hyperv/service.go:33-39`) and are not spoken here. **[mine]** The service speaks
   exactly one version. A change to the meaning of a request or a response changes the
   version and adds `v<N>.md`.
6. **[mine]** One request and one response per connection, as today
   (`driver/hyperv/service.go:137-150`). The client connects and writes one JSON object in
   UTF-8 followed by a newline. The service reads to the first newline, answers with one JSON
   object and a newline, and closes. It reads nothing after the newline. A connection that
   has sent no complete line when the 5 seconds of Defaults end is closed without a
   response and counted with the refusals as `bad_request`. The pipe is local
   only: the service serves no remote client (go-winio creates every instance with
   `FILE_PIPE_REJECT_REMOTE_CLIENTS`, `pipe.go:373`; a Windows CI test reads that flag).
7. **[Jeff]** A request larger than the cap is refused, and so is an unknown member.
   **[mine]** The cap is 4096 bytes, the newline included. The decoder is strict: the request
   must be one JSON object; a member the operation does not take, a member of the wrong JSON
   type, a member given twice and a missing required member are each refused with
   `bad_request`, and nothing on the host is read or changed for a refused request.
8. **[Jeff]** The request carries an operation, a validated build ID and, optionally, the
   durable network's name, and nothing else: the service derives every name and owns every
   address and prefix itself.
   **[mine]** The members' names, the operations' spellings, `ping`, and the build ID's
   pattern, which is the driver contract's (`specs/driver-contract/v1.schema.json:68-72`;
   `driver/hyperv/clean.go:22-35`):

   | Member | Type | Rule |
   |---|---|---|
   | `version` | integer | required; must be 3 |
   | `op` | string | required; `ping`, `ensure_network` or `teardown_network` |
   | `build_id` | string | required for `ensure_network` and `teardown_network`, not taken by `ping`; must match `^[a-z0-9]{8}$` |
   | `network` | string | optional, `ensure_network` only; the durable network's name (decision 10) |

9. **[mine]** Order of checks, each ending the request with its error: size
   (`request_too_large`); shape (`bad_request`); `version` (`version_mismatch`); `op`
   (`unknown_op`); `build_id` (`invalid_build_id`); `network` (`invalid_network`). A value is
   checked against its pattern over its whole length, before any use.
10. **[Jeff]** `network` is held to a strict pattern, and the pattern is
    `^[a-z0-9]([a-z0-9-]{0,30}[a-z0-9])?$`: 1 to 32 lowercase letters, digits and inner
    hyphens. **[mine]** Two values that match it are refused all the same, so that a durable
    network's names never equal a name the service derives or owns: one of the form
    `^warden-[a-z0-9]{8}(-nat)?$`, a build's, and `buildwarden-hyperv-service`, whose NAT
    name would be the service's own. The default name `warden-dev`
    (`driver/hyperv/driver.go:19`) passes. There is one way to name no durable network: the
    member is absent. An empty string is `invalid_network`. The service has no default
    network name of its own.
11. **[mine]** The response's members:

    | Member | Type | When |
    |---|---|---|
    | `version` | integer | always 3 |
    | `ok` | boolean | always |
    | `error` | object: `code`, `message`, `fix` (strings) | when `ok` is false |
    | `service_version` | string | `ping`, `ok` true |
    | `network` | object (decision 15) | `ensure_network`, `ok` true |
    | `teardown` | object (decision 20) | `teardown_network`, whenever the host was read |

    A response is at most 8192 bytes; `message` and `fix` are each cut to 1024 bytes of valid
    UTF-8, with control characters removed. `fix` may be empty. `message` may hold text the
    host returned and is for display only. Every other string in a response matches a pattern
    the specification gives: a switch name is `warden-<build ID>`; a NAT name is the
    service's or `<network>-nat`; a switch's Id is a GUID,
    `^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`; `nat_prefix` is an IPv4 CIDR in canonical
    form; `host_ip` is an IPv4 address; `service_version` matches `^[0-9A-Za-z.+-]{1,64}$`.
12. **[mine]** The error codes are a closed list: `request_too_large`, `bad_request`,
    `version_mismatch`, `unknown_op`, `invalid_build_id`, `invalid_network`,
    `ambiguous_name`, `switch_wrong_type`, `nat_unusable`, `too_many_networks`, `in_use`,
    `host_failed`, `timeout`, `internal`. Each code's message forms and fixes are a closed
    list, written in the specification and listed once, in "What a user sees". The fix
    crosses the pipe.
13. **[mine]** A version mismatch answers with the code `version_mismatch` and the
    response's `version`, which is always the service's own, so a client of another version
    can say which it met, as today (`driver/hyperv/service.go:174-187`). A request whose
    `version` cannot be read is `bad_request`.
14. **[mine]** `ping` reads and changes nothing on the host and answers `{"version":3,
    "ok":true,"service_version":"<the binary's version>"}`. It does not wait for the
    operation lock (decision 21); it waits to be accepted as any connection does
    (Defaults).

### Protocol 3: the operations

15. **[Jeff]** `ensure_network` makes the build's Private switch, named from the build ID,
    and answers with what it read back from the host. It also finds or makes the NAT the
    relay's upstream uses (decision 17). **[mine]** In three parts, in order:

    Reads, which change nothing. Every refusal that reading can find is made here, before
    the first change.
    1. The build switch is `warden-<build ID>`, the name today's driver gives it
       (`driver/hyperv/driver_windows.go:231`). By decision 16 it is absent (to create),
       or one Private switch (used as it is: the call is idempotent, as today,
       `driver/hyperv/provision_local_windows.go:43-44`), or a refusal.
    2. When it is to be created and the host already has 64 switches, of any type, whose
       names match `^warden-[a-z0-9]{8}$`, the request is refused with `too_many_networks`
       (decision 19).
    3. The NAT is chosen by decision 17. When it exists, decision 18's checks are made of
       it. When it is to be created, decision 17's conditions for creating are checked.

    Changes. The build switch is created when absent, and the service's NAT by decision 17
    when it is to be created. The service records each thing this request created.

    The answer is `network`: `build_switch`, `build_switch_id`, `build_switch_created`
    (boolean), `nat` (its name), `nat_switch_id`, `nat_created` (boolean), `nat_prefix` and
    `host_ip`. Every member is read from the host after the changes: the build switch is
    read again by its Id and must be exactly one Private switch; the NAT again passes
    decision 18. Nothing is copied from a constant or from the result of a creating call.

    Rollback. A request that fails after it created something removes exactly what it
    created, last first (the NAT, the NAT's switch, the build switch), reads the host after
    each removal, and names in `message` anything of it that remains. It never removes or
    changes a thing it did not create in this request. The rollback has its own 30 seconds,
    outside the operation's limit; when they end first, `message` names everything the
    request began or created that has not been read as gone.
16. **[mine]** A switch's name is not its identity. Two switches can hold one name, and
    names are matched without regard to case (both inferred, N11). So every read of a switch
    by name must return exactly one object: none is absent, and more than one is a refusal,
    `ambiguous_name`, with nothing changed. The type test, the count of attached adapters
    and the removal are made of that one object by its Id, never by its name again, and the
    answer gives the Id so that a client can attach by Id.
17. **[Jeff]** The NAT is one of two, and the service uses and returns no NAT name but
    these:
    - With `network` in the request: `<network>-nat`, the durable network's. When it does
      not exist the request is refused, naming `warden setup`: a network that was named is
      not replaced by another.
    - With none: the service's own NAT, `buildwarden-hyperv-service-nat`. On a host with
      no NAT it is created. Any other NAT on the host is a refusal that names it, with
      nothing changed.

    The service's NAT is durable and shared by all builds, and no `teardown_network`
    removes it.

    **[mine]** The rest of it:
    - `<network>-nat` is used whatever its prefix (`warden setup --driver hyperv` makes
      it, `driver/hyperv/setup.go:109`).
    - Both refusals carry the code `nat_unusable`. The second's fix gives the two ways on:
      send the durable network's name, or remove that NAT.
    - The service's NAT is created only when two things are read first: the host has no
      NAT at all, and no switch has the service's NAT's name. A switch of that name
      without its NAT is a refusal, `nat_unusable`, with the command that removes the
      switch. Why: a host has one NAT in practice
      (`driver/hyperv/provision_local_windows.go:34-36`; inferred, N6), so a second is not
      made beside another, and the refusal comes before anything is created.
    - Creation makes the Internal switch `buildwarden-hyperv-service-nat`, adds the host
      address to that new switch's host vNIC, and makes the NAT of that name on the
      service's prefix, in the order of today's creation
      (`driver/hyperv/ensurenet.go:63-84`). The service addresses only a vNIC it has just
      created, and removes no address from any interface.
    - `uninstall` leaves the service's NAT (decision 30). The answer names the NAT, and
      `nat_created` says whether this request made it.
18. **[mine]** A NAT that is used, found or just created, must pass all of these, or the
    request is refused with `nat_unusable` (`switch_wrong_type` or `ambiguous_name` for the
    switch): it has an IPv4 internal prefix; exactly one switch has its name
    (`driver/hyperv/ensurenet.go:57-61`), and that switch is Internal; and that switch's own
    host vNIC, found from the switch's Id and not from an interface's display name, holds
    exactly one IPv4 address inside the NAT's prefix (`driver/hyperv/natread.go:66-98`). A
    NAT that was found is never re-addressed (`driver/hyperv/provision_local_windows.go:40-43`).
    That the vNIC found from the switch is the interface `vEthernet (<name>)` is inferred
    (N13).
19. **[Jeff]** The service owns the address constants. **[mine]** They are the prefix
    `192.168.240.0/20` and the host address `192.168.240.1`, today's defaults
    (`driver/hyperv/setup.go:17-20`). The cap on build switches is 64, the number
    `driver/hyperv/setup.go:41` gives the durable network's slots, counted as decision 15
    says: it bounds what the
    members can leave on the host together, and its fix names `teardown_network`.
20. **[Jeff]** `teardown_network` removes the build's network, refuses a switch that still has
    a VM attached, keeps no state about users, and reports what it removed. **[mine]**
    - Its one name is the build switch `warden-<build ID>`. **[Jeff]** It never removes
      a NAT or a NAT's switch.
    - It answers `teardown`: `build_switch`, `result` and, for `in_use`, `attached`.
      Absent: `result` is `absent`, `ok` true, so a second teardown is `ok`. More than one
      switch of the name: `ambiguous_name`. One that is not Private: `switch_wrong_type`.
      One with any VM network adapter attached, whatever the VM's state, as
      `Get-VMNetworkAdapter -All` reports it (the test `warden setup` makes of a slot
      switch, `driver/hyperv/setupslots.go:27-30`; inferred for a stopped VM, N5): `in_use`,
      with `attached` the number of adapters. In each refusal `result` is `not_removed`,
      `ok` is false, the error's code is the one named, and nothing is removed.
    - Otherwise the switch is removed, by its Id, in the same host call that counted its
      adapters, and the service then reads the host again: gone is `removed`, `ok` true;
      still there is `host_failed` with `not_removed`. The reason a teardown gives is always
      its error code: there is no second vocabulary.
    - A VM attached between the count and the removal is outside the service's lock.
      Whether the host then refuses the removal is unknown (N10); the specification says a
      build whose switch Id is gone has failed.
21. **[mine]** `ensure_network` and `teardown_network` run one at a time across the whole
    service; a request waits for the one before it, because finding no NAT and creating one
    are two steps. The wait counts against the operation's time limit (Defaults). A request
    whose client has gone when its turn comes is dropped without touching the host, and
    logged. The lock is released before the response is written, and the write has 5
    seconds.
22. **[mine]** `timeout` means the host's state is not known: a host command that is stopped
    may have handed work to the host that still completes (inferred). The rollback of
    decision 15 runs all the same, the `message` names what this request had begun, and the
    specification tells a client that receives `timeout` from `ensure_network` to send
    `teardown_network` for that build ID.

### How values reach the host

23. **[mine]** The host is reached through PowerShell, as today. The script texts are
    constants of the program. Each value a script needs is handed to the PowerShell process
    in an environment variable of that one process, named with the one prefix `BWHVS_`, and
    the script reads it as data. Whether the builder passes the constant script by
    `-Command` or `-EncodedCommand` is the builder's; values travel in the environment only.
24. **[mine]** Every value that reaches a script is one of: a constant of the service; a name
    derived from a build ID that matched its pattern; `<network>-nat` from a network that
    matched its pattern; or a switch's Id that the host returned and that matched the GUID
    pattern. Each holds only lowercase letters, digits and hyphens (a prefix and an address
    also dots and a slash).
25. **[mine]** How PowerShell is started, all of it fixed by the service:
    - The program is `<System32>\WindowsPowerShell\v1.0\powershell.exe`, by full path, the
      system directory asked of Windows, with `-NoProfile -NonInteractive`.
    - Its environment is built by the service, not inherited: the system root and
      directory, a `PATH` of the system directory only, a `PSModulePath` of the system
      directory's module directory only, and the `BWHVS_` values. Its working directory is
      the system directory. What else PowerShell needs to start is found by the builder on
      Windows CI and added as a constant or a value asked of Windows.
    - Each script begins with strict mode and stop-on-error, imports the Hyper-V, NetNat and
      NetTCPIP modules by their full paths under that module directory, calls every cmdlet
      by its module-qualified name (`Hyper-V\Get-VMSwitch`), and ends with a completion
      line, as today (`driver/hyperv/psoutput.go:8-13`).
    That these modules load and run this way under LocalSystem, with the machine's
    execution policy, is inferred (N2).
26. **[mine]** The host's own interfaces (WMI, the Host Compute Network API) are not used in
    this item: they need a COM or HCN dependency and their NAT handling would have to be
    proven again. The host layer is behind one interface, so a later item can replace it
    without a protocol change.

### The pipe, the service and its commands

27. **[Jeff]** The pipe is `\\.\pipe\buildwarden-hyperv-service`, and members of the Hyper-V
    Administrators group use it without elevation. **[mine]**
    - Who may connect is who may today (`driver/hyperv/service_windows.go:26-31`):
      LocalSystem, the built-in Administrators and Hyper-V Administrators (S-1-5-32-578).
    - The descriptor, written in the specification: a protected DACL that inherits nothing,
      with one entry for each. LocalSystem holds full control. Each group holds the mask
      `0x00120083`: read data, write data, read attributes, read control and synchronize.
      The descriptor names no owner, so a test process can create it too.
    - The client dials with exactly that mask (`DialPipeAccess`, go-winio `pipe.go:272`)
      and at the anonymous impersonation level, which that call fixes (`pipe.go:218`,
      `:264`, `:273`). That go-winio serves a connection opened with this mask is inferred;
      a Windows CI test shows it (N3).
    - The service creates the first instance of the pipe's name (go-winio creates it with
      `FILE_CREATE`, `pipe.go:378-381`, `:509`), and when it cannot, it does not start: it
      logs `the pipe name is held by another process` and stops.
    - Before a client sends anything, it reads the process id of the pipe's server
      (`GetNamedPipeServerProcessId`, x/sys `windows/syscall_windows.go:172`) and the
      process id the service control manager reports for `BuildWardenHyperVService`, which
      a non-elevated process may query (`driver/hyperv/service_windows.go:54-60` does so
      for the linked service). Unless they are equal it sends nothing and reports `the pipe
      is not served by BuildWardenHyperVService`, with the fix. That a member's non-elevated
      process can read both is inferred (N3).
28. **[mine]** The service is registered as `BuildWardenHyperVService` **[Jeff]**, display
    name `BuildWarden Hyper-V network service`, account LocalSystem and automatic start, both
    as today (`driver/hyperv/service_windows.go:228-234`; that an unset account is
    LocalSystem is inferred, N1), with the image path quoted: `"<file>" run`. It accepts stop
    and shutdown; on either it stops accepting connections and waits up to 30 seconds for a
    request in progress before it reports stopped. An operation, or its rollback, still
    running when the 30 seconds end is ended there: its host command is stopped, no
    rollback is started or continued, one event log entry names what the request had
    begun and created, and the client's connection closes without a response. What such a
    request leaves is met by the rules a later request already has: a build switch is used
    as it is or removed by `teardown_network` (decisions 15, 20), and the service's switch
    without its NAT is refused with the command that removes it (decision 17). A
    restricted service SID and a reduced
    list of required privileges are not attempted in this item: which privileges the
    Hyper-V and NetNat cmdlets need under such a token cannot be found without a Windows
    host, and a wrong list fails at run time. It is the idea
    `hyperv-service-restricted-identity` (shown to Jeff, and filed on his word).
29. **[mine]** The binary's commands. Each prints its result on standard output; an error is
    `ERROR: <message>` and, when there is one, `To fix: <fix>` on standard error. Exit codes:
    0 done; 1 failed; 2 a usage error.
    - `install` and `uninstall`: decision 30.
    - `run`: the service control manager's entry. **[Jeff]** Started any other
      way it refuses, naming `install`.
    - `request`: **[Jeff]** a small command that sends one request, which the native
      round uses. **[mine]** Its form is `request <ping|ensure_network|teardown_network>
      [--build-id <id>] [--network <name>]`, the operation spelled as on the wire; any
      other operation is a usage error. It sends one request over the pipe through the
      client package, prints the response as one line of JSON, and exits 0 when `ok` is
      true, 1 when it is false or the pipe did not answer. It sends the build ID and the
      network it is given without checking them, so that the service's answers can be
      seen.
    - `version`: prints `warden-hyperv-service <version> (protocol 3)`.
30. **[Jeff]** `install` and `uninstall`, each from an elevated shell. `install` copies
    the service to a `BuildWarden` directory under Program Files, checks the directory and
    the file by reading them back, and registers the copy; `uninstall` removes it.
    Uninstall then install is the one documented step for a new version. Neither touches
    `WardenHyperV`.

    **[mine]** `install`, in order, stopping at the first failure:
    1. Refuses when `BuildWardenHyperVService` is registered, naming the registered file;
       a registration that Windows has marked for deletion has its own message and fix.
    2. The directory is `BuildWarden` under the Program Files directory that Windows's
       known-folder call returns (x/sys `windows/syscall_windows.go:1579`), never a value
       of the shell's environment. It is created when absent. Before anything is written
       into it, its owner and DACL are read back by step 4's rule: a directory that fails
       it is refused with what was read and nothing written, a file already there left
       as it is and the directory removed if install created it.
    3. It copies the running image, read through a handle that denies writers, to
       `warden-hyperv-service.exe` there, as a new file: what is already at that path,
       with no registration, is removed first, and the creation does not follow a link.
       The copy's SHA-256 must equal the source's, and is printed, so that it can be
       compared with a release's `.sha256`.
    4. It reads back the owner and the DACL of the directory, again, and of the copy. Unless every
       principal that can write, delete or change either is LocalSystem, Administrators or
       TrustedInstaller, and neither is a reparse point, it removes its copy (and the
       directory if it created it), changes no ACL, and refuses with what it read.
    5. It registers the event source (decision 31) and the service, and starts it.
    6. It reports success only when the service control manager says Running, the pipe's
       server is that service's process (decision 27), and a `ping` answers at protocol 3,
       all within 30 seconds. Otherwise it says which of the three failed and what is
       registered.

    **[mine]** `uninstall` stops the service and waits up to 30 seconds for its process to
    exit, not only for the stopped state. If the process has not exited it removes nothing
    more and exits 1, naming what remains. Then it deletes the registration, the event
    source and the copy, and the `BuildWarden` directory when that is then empty; it keeps
    no record of who created the directory, and a directory that holds anything else is
    left. It reads each again and prints one line for each: the service, the event source
    and the file as removed or remaining, the directory as removed, left because it is not
    empty, or remaining. Any that remains is exit 1 with its fix; a directory left because
    it is not empty is not a failure. Not registered: it says so, removes a copy, a source
    and an empty directory that are still there, and exits 0. It touches no switch and no
    NAT and prints the two commands that remove the service's NAT.
31. **[Jeff]** The service logs to the Windows Application event log. **[mine]** Its
    source is `BuildWardenHyperVService`. It logs its start with its version and the pipe,
    its stop, a failure to listen; one entry for each `ensure_network` and
    `teardown_network` with the operation, the build ID, the names made, found, removed
    and not removed, and the time taken; and refused requests as one entry a minute,
    giving the count for each error code and none of their text. Operations are logged at
    most 60 a minute, with one entry that counts the rest. The source's registry values
    are constants and its message
    file is a file under the system directory (inferred, N8). Text from the host is logged
    as one insertion string, with `%` and control characters made inert, the same cleaned
    text `message` carries. It logs no `ping` and keeps no file.

### Beside the old service

32. **[Jeff]** The old service is left alone, and both can be installed at once. **[mine]**
    What the two share on one machine:
    - Names. `WardenHyperV` on `\\.\pipe\warden-hyperv-svc` (`driver/hyperv/service.go:27`,
      `:31`) and the new service on its own pipe never answer for each other.
    - Build switches. Both name a build's switch `warden-<build ID>`. The new service acts
      on any switch of that name that passes decisions 16 and 20, whichever path created
      it.
    - The durable network. `warden setup --driver hyperv` makes it in process, elevated
      (`driver/hyperv/setup.go:109`); the new service only reads `<network>-nat`.
    - The NAT. Both use `192.168.240.0/20`, and a host has one NAT. `docs/service.md` says:
      on a machine that runs both, run `warden setup --driver hyperv` once and send the
      network's name, and both use the durable network's NAT.
    - The two services do not serialise against each other; where their work meets, one
      request is refused by decision 17 or answers `host_failed`, and changes nothing.

### The protocol's home, and the repository's documents

33. **[Jeff]** The protocol is this repository's own specification,
    `specs/hyperv-service/v3.md`. It is not a program seam: it has no entry in
    buildwarden/buildwarden-specs and no separate conformance suite, and the file is
    listed under the profile's security paths (decision 38). **[mine]** It is written in
    the form of buildwarden/buildwarden's
    `specs/driver-contract/v1.md`: status Unstable, numbered requirements (`HVS-1` and up),
    every member and pattern, each operation, the error codes with their messages and
    fixes, the pipe's name, its descriptor and the client's checks, and example requests
    and responses. A test decodes every example in the file with the strict decoder and
    checks each response against the patterns. There is no JSON schema file: one server
    and one client live in one module.
34. **[mine]** `docs/service.md` is the user's page: what the service is for, install and
    uninstall, the upgrade step, who may use it, what it creates on the host and what it
    leaves, the cap, the event log, the old service beside it, and how to remove the
    service's NAT. `README.md` and `AGENTS.md` are rewritten (decision 36).

### Adopting the repository

35. **[Jeff]** The item adds a Go module, a loop profile, a Windows CI job and a rewritten
    `AGENTS.md`, and removes the old-loop files. **[mine]** Those files are `.entire/` and
    `.github/workflows/flow18.yml`: the adopted relay repository has neither (read by GET at
    `program/componentization`), and this trunk's ruleset requires only `ci-ok` (read by
    GET), so no required check goes with them. A `Makefile` gives the three commands the
    other repositories have: `make build` (writes `dist/warden-hyperv-service.exe` for
    windows/amd64, without cgo, from any OS), `make test` (`go test ./...`) and `make lint`
    (`gofmt` clean, `go vet ./...`, and `golangci-lint run` with buildwarden/buildwarden's
    `.golangci.yml` copied), each honouring `GOOS`. `golangci-lint` is the tool the loop's
    own `make lint` already needs on a cloud worker (`Makefile:4` there).
36. **[mine]** `AGENTS.md` follows the relay's (buildwarden/buildwarden-relay, `AGENTS.md` at
    `program/componentization`): a map and "Working here". The map points to
    `specs/hyperv-service/v3.md`, `docs/service.md`, the commands, the standards in
    buildwarden/buildwarden's `docs/development/` until they move, the program document and
    `LOOP.md` in buildwarden/buildwarden-ai-workflow, and `loop-profile.yaml`. "Working here"
    says: the trunks move only by merged pull requests; before pushing, `make lint`, `GOOS=
    windows make lint` and `make test`; a change under the profile's `triggers.security` is
    Jeff's review; and how `windows-hyperv` validates (decision 37). The lines about
    `.entire` and FLOW-18 go. `README.md` says what the repository holds now.
37. **[mine]** How `windows-hyperv` validates, as `AGENTS.md` states it. The loop has no
    attended flag for a host (`DESIGN.md:337`; the idea `loop-attended-host-round` is filed
    for one), so the step is offered to the machine's
    scheduled, unattended session as soon as build passes. Unattended, the session runs
    `make test` and `make build` and none of the cases, and gives the step back with the
    reason `attended: needs Jeff's elevated shell; run /native attended windows-desktop`.
    A second unattended run at the same commits before Jeff's round raises the loop's stall
    question, which blocks the item until he answers (`LOOP.md`, "Items and steps"); that is
    expected here. Attended, the session runs the item's native cases (Tests)
    **[Jeff]**.
38. **[Jeff]** The repository gets a loop profile, and the specification is under its
    security paths. **[mine]** It is `loop-profile.yaml`, at the root, as the relay's is,
    and everything else in it:

    ```yaml
    version: 1
    trunk: program/componentization
    fast_gate:
      - [make, lint]
      - [make, test]
    platform_gate:
      goos: [windows, linux]
      command: [make, lint]
    toolchain_check: [go, version]
    native:
      check:
        windows-hyperv:
          - [sc.exe, query, vmms]
      unaffected:
        windows-hyperv: [docs/, .github/, README.md, AGENTS.md, CLAUDE.md, LICENSE,
                         loop-profile.yaml]
    triggers:
      security: [internal/service/, cmd/warden-hyperv-service/, specs/, .github/,
                 Makefile, .golangci.yml, go.mod, go.sum, loop-profile.yaml]
      surface: [cmd/warden-hyperv-service/, docs/]
    ```

    The fast gate runs on the cloud worker, which is Linux; the platform gate
    vets the Windows files from Linux. The service's untagged code is linted and tested for
    Linux though only a Windows binary is built (shown to Jeff). There is no
    `native.prepare`. The security paths are
    wide on purpose: they hold the specification, which is the privileged interface, and
    every file that decides what `make lint` and the build do. There
    is no `triggers.seam`, which `wf status` reports. That `sc.exe query vmms` exits
    non-zero on a machine without Hyper-V is inferred (N14).
39. **[mine]** `.github/workflows/ci.yml` keeps `ci-ok` as the one required check, with the
    relay's hardening (a read-only token, no persisted credentials, actions pinned by commit,
    a timeout on every job, one run per pull request). Its jobs: `lint` on Linux (`make lint`
    and `GOOS=windows make lint`); `test` on Linux and on Windows (`make test`); `build` on
    Windows (`make build`, then `dist\warden-hyperv-service.exe version`); and
    `release-build`, which builds the release's archive as decision 40 does and publishes
    nothing. The scaffold's "no go.mod yet" branch goes.
40. **[Jeff]** The service releases under the tag prefix `service/v*`, apart from the
    driver's. **[mine]** `.github/workflows/release-service.yml` runs on a pushed tag
    `service/v*` and on nothing else. **[Jeff]** Its first step refuses,
    publishing nothing, any tag that is not `service/v<major>.<minor>.<patch>` exactly, so
    what it publishes for is inside the set of tags the repository reserves. For such a tag
    it builds `warden-hyperv-service.exe` for windows/amd64 **[Jeff]**,
    without cgo, with `-trimpath` and the version from the tag, and publishes a GitHub
    release named for the tag with `warden-hyperv-service_<version>_windows_amd64.zip` (the
    binary, `LICENSE`, `docs/service.md`) and its `.sha256`. No release is made by this
    item, and whether a first release is cut from `program/componentization` or only from
    `main` is Jeff's to decide later (**[mine]**, shown to Jeff); no agent makes a tag
    (`LOOP.md`, "Never"). The build fetches public Go modules
    and nothing of BuildWarden's own releases, artifacts or verification (GLOBAL-12), and a
    source build (`make build`) installs exactly as a released file does.

## How it works

One repository, buildwarden/buildwarden-driver-hyperv, `feat/hyperv-service` to
`program/componentization`. One pull request.

A request.

```
accept a connection on the pipe             (at most 16 at once; local clients only)
read to the first newline, at most 4096 bytes, within 5 s  (no line by then -> close)
decode strictly; check version, op, build_id, network   -> refuse with a code, count it, close
ping              -> answer
ensure_network    -> wait for the service's one operation lock; client gone -> drop
                     READ   switch warden-<id>: none | one Private | refuse
                            64 switches ^warden-[a-z0-9]{8}$ already, this one new -> refuse
                            NAT: with network, <network>-nat must exist
                                 without, the service's; absent -> created only if the
                                 host has no other NAT and no switch of its name,
                                 else refuse
                            a NAT that exists: one Internal switch, one host address
                     CHANGE create the build switch; create the service's NAT
                     READ   the build switch by Id; the NAT, its switch, its host address
                     on failure: remove what this request created, read again (30 s)
teardown_network  -> wait for the lock; client gone -> drop
                     switch warden-<id>: none -> absent | several, not Private, attached
                     -> refuse | count and remove by Id in one call, read again
release the lock; write one JSON object and a newline within 5 s; close; log
```

The handler is a function from a decoded request and a host to a response, with no I/O of
its own, as `handleServiceRequest` is today (`driver/hyperv/service.go:96-135`). The host is
an interface of a few calls; the in-memory host of the tests and the PowerShell host of
Windows both implement it. Its exact shape is the builder's.

Adoption, in order.

1. The design is marked with its triggers raised by word, since the repository has no
   profile yet: `security` (a new privileged boundary) and `surface` (a new program and its
   documents); and `departure`, for the one sentence of the brief that Jeff amended and
   accepted in the sitting (decision 1). There is no `seam` (decision 33). Jeff's
   `design-review` follows, and build waits for it.
2. **Jeff, before build:** `windows-desktop` has a clone at
   `.dev/checkouts/buildwarden/buildwarden-driver-hyperv`. `config.yaml` already lists the
   repository for that machine (`.dev/queue/config.yaml:68`); `wf` prints the command and
   never clones, and a machine without the clone skips the item and cannot merge it.
3. Build. One pull request carries everything: the module, the code, the specification, the
   documents, the profile, the workflows, and the removal of `.entire/` and `flow18.yml`.
   Its own `ci.yml` runs on it. `config.yaml` names no profile for this repository yet
   (`:41-44`), which has three effects until step 7: `wf mark hyperv-service build pass`
   runs no gate and its note says so (`LOOP.md`, "Build"), so the builder runs `make lint`,
   `GOOS=windows make lint` and `make test` before each push and CI holds them; no trigger
   is raised from the paths a branch changes, only by word; and no `native.unaffected` is
   read, so every push to the branch, a documentation fix after review included, owes the
   attended round again (`LOOP.md`, "Items and steps").
4. `validate/windows-hyperv`, attended, at the pushed head (decision 37; Tests).
5. Review and publish.
6. The merge, which `config.yaml` gives the machine `windows-desktop` on this trunk (`:44`).
7. **Jeff, after the merge and not before:** through `wf commit` as `jeff`, the hyperv entry
   of `config.yaml` gains `profile: loop-profile.yaml` and lists `program/componentization`
   first, as the relay's entry does (`:20-24`). `wf` reads a profile at the trunk and fails
   on a named profile the trunk does not have (`cmd/wf/world.go:91-95`), and a profile's
   `trunk` must equal the entry's first trunk (`internal/profile/profile.go:135-143`); so
   before the merge the edit would stop every `wf` command that reads this repository.

## What a user sees

A new program, `warden-hyperv-service.exe`. `warden` and the linked driver are unchanged,
and nothing uses the new service until the driver's conversion.

- `warden-hyperv-service.exe install` prints
  `Installed BuildWardenHyperVService (LocalSystem, automatic start).`, then
  `  file: <the registered file>`, `  sha256: <its hash>` and
  `  pipe: \\.\pipe\buildwarden-hyperv-service (protocol 3)`. Its refusals, each `message` /
  `fix`:
  - `install needs an elevated shell` / `open a terminal with Run as administrator and run
    it again`;
  - `BuildWardenHyperVService is already installed (<its file>)` / `run
    warden-hyperv-service.exe uninstall, then install`;
  - `BuildWardenHyperVService is marked for deletion` / `close the Services console and
    any tool that has the service open, then install again; a restart clears it`;
  - `<directory or file> can be written by <principal>` or `... is a link` / `give write
    access to that directory to administrators only, or remove it, then install again`;
  - `the copy does not match the running file` / `run install again`;
  - `BuildWardenHyperVService did not reach Running: <why>`, `the pipe name is held by
    another process`, or `... does not answer at protocol 3: <why>` / `see the Application
    event log, source BuildWardenHyperVService; then uninstall and install`.
- `uninstall` prints one line each for the service, the event source and the file, `removed`
  or `remains: <why>`, one for the directory, `removed`, `left: not empty` or `remains:
  <why>`, then `Networks are left as they are. To remove the service's NAT:
  Remove-NetNat -Name buildwarden-hyperv-service-nat; then Remove-VMSwitch -Name
  buildwarden-hyperv-service-nat`. Not registered: `BuildWardenHyperVService is not
  installed.`, exit 0. The service's process did not exit: `BuildWardenHyperVService did not
  stop in 30 s; nothing was removed` / `end the process warden-hyperv-service.exe from an
  elevated shell, then uninstall again`, exit 1. Not elevated: as install.
- `run` from a shell: `run is started by the service control manager` / `install the
  service: warden-hyperv-service.exe install (elevated)`, exit 1.
- `request` prints the response, for example
  `{"version":3,"ok":true,"network":{"build_switch":"warden-k3v9x2ab","build_switch_id":"5b0c2a1e-7d3f-4c7a-9a55-0e2f6c1d8b90","build_switch_created":true,"nat":"buildwarden-hyperv-service-nat","nat_switch_id":"0d9e8c7b-6a5f-4e3d-8c2b-1a0f9e8d7c6b","nat_created":true,"nat_prefix":"192.168.240.0/20","host_ip":"192.168.240.1"}}`
  and
  `{"version":3,"ok":false,"error":{"code":"in_use","message":"the switch warden-k3v9x2ab has 1 VM network adapter attached","fix":"remove or disconnect those VMs, then ask again"},"teardown":{"build_switch":"warden-k3v9x2ab","result":"not_removed","attached":1}}`.
  When the pipe does not open: `the service does not answer on <pipe>: <why>` / `install it
  from an elevated shell (warden-hyperv-service.exe install), or start it (Start-Service
  BuildWardenHyperVService)`; for a user who is not a member, `<why>` is Windows's access
  refusal and the fix adds `or join the Hyper-V Administrators group and sign in again`.
  When the pipe's server is not the service: `the pipe <pipe> is not served by
  BuildWardenHyperVService` / `from an elevated shell: Get-Service BuildWardenHyperVService;
  start it, or uninstall and install`.
- `version`, `--help`, and exit 2 with the usage for anything else.
- The errors of a response, each `code`: `message` / `fix`:
  - `request_too_large`: `the request is larger than 4096 bytes` / empty;
  - `bad_request`: `the request is not one JSON object of protocol 3: <what>` / empty;
  - `version_mismatch`: `the service speaks protocol 3; the request is protocol <N>` /
    `install the warden-hyperv-service.exe that matches the driver: from an elevated shell,
    warden-hyperv-service.exe uninstall, then install with that file`;
  - `unknown_op`: `the service has no operation of that name; it has ping, ensure_network and
    teardown_network` / empty;
  - `invalid_build_id`: `build_id must be eight lowercase letters and digits` / empty;
  - `invalid_network`: `network must be 1 to 32 lowercase letters, digits and inner hyphens,
    and not a build's name or the service's` / `rename the durable network with warden setup
    --driver hyperv --network <name>, or send none`;
  - `ambiguous_name`: `<n> switches are named <name>` / `from an elevated shell, list them
    (Get-VMSwitch -Name <name> | Format-List Name, Id, SwitchType) and remove or rename all
    but one`;
  - `switch_wrong_type`: `the switch <name> exists as <type>, expected <Private|Internal>` /
    `remove it from an elevated shell (Remove-VMSwitch -Name <name>) once nothing uses it`;
  - `nat_unusable`: one of `the durable network <network> has no NAT <network>-nat` / `run
    warden setup --driver hyperv --network <network> from an elevated shell`; `the host
    already has the NAT <name>, so the service's cannot be made` / `send the durable
    network's name, or remove that NAT from an elevated shell (Remove-NetNat)`; `the switch
    buildwarden-hyperv-service-nat exists without its NAT` / `remove it from an elevated
    shell (Remove-VMSwitch -Name buildwarden-hyperv-service-nat)`; `the NAT <name> has no
    vSwitch`, `... no IPv4 prefix`, `the host vNIC of NAT <name> has no address in its
    prefix <prefix>`, `... has more than one address in its prefix` / for `<network>-nat`,
    `run warden setup --driver hyperv --network <network> from an elevated shell`; for the
    service's own NAT, `once no build is running, from an elevated shell: Remove-NetNat
    -Name buildwarden-hyperv-service-nat; then Remove-VMSwitch -Name
    buildwarden-hyperv-service-nat; then ask again`;
  - `too_many_networks`: `the host has 64 switches named warden-<build ID>` / `remove the
    ones no build uses: warden-hyperv-service.exe request teardown_network --build-id <id>`;
  - `in_use`: as in the example;
  - `host_failed`: `<the step>: <the host's error>`, and after a rollback `; still on the
    host: <names>` / empty, or the command that removes what remains;
  - `timeout`: `<the step> did not finish in <n> s; the host's state is not known` / `send
    teardown_network for this build ID, then ask again; if it repeats, restart the service
    from an elevated shell (Restart-Service BuildWardenHyperVService)`;
  - `internal`: `<what>` / empty.
  A message never repeats a refused request's text.
- In the Services console and `Get-Service`: `BuildWardenHyperVService`, "BuildWarden Hyper-V
  network service", automatic, LocalSystem. In the Application event log: decision 31's
  entries. On the host: per build, a Private switch `warden-<build ID>`; once, the Internal
  switch and NAT `buildwarden-hyperv-service-nat` on `192.168.240.0/20`.
- The documents: `docs/service.md`, `specs/hyperv-service/v3.md`, the rewritten `README.md`.
- A release, when Jeff tags one: decision 40's archive.

## Defaults and fallbacks

Added, each **[mine]** unless marked:

- The request cap is 4096 bytes and the response cap 8192; `message` and `fix` are cut to
  1024 bytes each.
- The service waits 5 seconds for a connection's request and 5 for the client to take the
  response, serves at most 16 connections at once (more wait to be accepted), and gives
  `ensure_network` 120 seconds and `teardown_network` 60, the waits today's client allows
  (`driver/hyperv/client_windows.go:37`, `:51`), its turn at the lock included; a host
  command still running then is stopped and the answer is `timeout`. A rollback has 30
  seconds more. A connection with no complete request after its 5 seconds is closed
  without a response.
- `request` waits 5 seconds to connect, as today's client (`client_windows.go:30`), then the
  operation's limit plus 45 seconds; `ping` 2 seconds.
- `install` waits 30 seconds for the service to answer; `uninstall` and a stop wait 30
  seconds. A stop or shutdown ends an operation still running after its 30 seconds, with
  no rollback (decision 28).
- `uninstall` removes the `BuildWarden` directory only when it is empty.
- No `network` member means the service's own NAT is the one used (decision 17). There is
  no fallback from a named network to another NAT, and none from the service's NAT to
  another **[Jeff]**.
- At most 64 switches on the host, of any type, named as a build's,
  `^warden-[a-z0-9]{8}$` (decisions 15, 19).
- At most 60 operation entries a minute in the event log.
- One event log entry a minute for refusals.
- The constants `192.168.240.0/20`, `192.168.240.1` and `buildwarden-hyperv-service-nat`.
- The binary's version is `dev` unless set at link time; `make build` sets none.
- The install directory is `BuildWarden` under Program Files **[Jeff]**.

Kept from today's code, and relied on:

- LocalSystem and automatic start; no recovery action is configured, so a service that
  fails stays stopped until started.
- An existing Private `warden-<build ID>` is used, not recreated; a NAT that was found is
  never re-addressed.

The service uses a NAT by name only, `<network>-nat` or its own, and one NAT serves every
build **[Jeff]**.

## Security

The boundary is the pipe: on one side LocalSystem, on the other any local process of a
member of Administrators or Hyper-V Administrators. It is a new privileged surface on a
machine that installs it. The old service, its pipe and its registration are not changed by
this item; the removal item tells users to uninstall it **[Jeff]**.

- Who may ask: the three principals of decision 27, local clients only. The service keeps
  no record of who asked and does not tell one member from another **[Jeff]**.
- What the service lends. Making a switch needs full Administrator
  (`driver/hyperv/capability.go:16`); the service lends members exactly this much of it: up
  to 64 Private switches named `warden-<build ID>`, that is `^warden-[a-z0-9]{8}$`; once,
  the Internal switch and NAT `buildwarden-hyperv-service-nat` on a fixed prefix, on a
  host with no other NAT; the removal of one Private switch of such a name that has no VM
  network
  adapter attached; and event log entries at a bounded rate. A member cannot name a switch,
  a NAT, an address or a prefix, and the service removes no NAT, no NAT's switch, no
  address, no switch with a VM attached, no switch that shares its name with another, and
  no switch of any other name. The durable network's switches, `<network>-nat` and
  `<network>-<slot>`, never match `^warden-[a-z0-9]{8}$`: each ends in a hyphen and `nat`
  or a slot's index, which is at most 63 (`driver/hyperv/setup.go:41`), so after `warden-`
  it holds a hyphen or fewer than eight characters; decision 10 refuses a network that is
  itself of a build's form. What a member's own non-elevated process can do to a
  switch directly is not known from the code and is recorded natively (N12), so that this
  list is read against fact.
- Teardown and other members' builds. The service acts on any Private, unattached switch of
  a build's name, whoever made it. So between a build's `ensure_network` and the attachment
  of its first VM, another member's `teardown_network` for that build ID removes its
  switch, and a later `ensure_network` makes a new one under the same name with a new Id.
  This is the cost of Jeff's rule that teardown needs no stored state; the answer's
  `build_switch_id` is what lets a client see it.
- Names are not identities (decision 16): every act is on one object by Id, and a name held
  twice is refused.
- How a value reaches the host: decisions 7 to 10 admit two caller strings, each matched
  whole against its pattern before any use; decisions 23 and 24 keep every script constant
  and hand values over as data; decision 25 fixes the program, its environment, its
  modules and its working directory. A refused request reaches no host call and is logged
  without its text.
- The file LocalSystem runs: `install` checks the directory and the file by reading them
  back **[Jeff]**. What it checks is that only LocalSystem, Administrators and
  TrustedInstaller can write either and that the file is the one that was running; it
  refuses otherwise.
- The pipe: the two groups hold read and write on the pipe; the service creates the
  first instance of the name or does not start; a client offers anonymous impersonation
  and sends nothing until it has seen that the pipe's server is the registered service's
  process; `install` reports success only on the same check. The `request` command prints
  what it receives and acts on nothing.
- Responses: every string but `message` and `fix` matches a pattern, so a client can check
  each before it uses one; `message` carries cleaned host text, which may name other users'
  VMs or switches, and is for display.
- Availability: one member can hold the operation lock for an operation's time limit; can
  fill the 16 connections, each for 5 seconds when it sends nothing and for up to an
  operation's limit when it sends an operation that waits for the lock; and can fill the
  64 build switches, which any member can free again by teardown. Builds by others then
  wait, time out or are refused, and a `ping`, which does not wait for the lock, waits
  with them to be accepted. The
  members are the machine's Hyper-V administrators, who can already stop each other's VMs.
- The service runs as LocalSystem with its full privileges, and no reduction of them is
  attempted (decision 28; shown to Jeff; the idea `hyperv-service-restricted-identity`).
- The release has no code signature and no attestation; the archive's `.sha256` is
  information about it, not a trust root (GLOBAL-12). CI's token is read-only; the release
  workflow alone may write a release, and only for a tag `service/v<major>.<minor>.<patch>`.
  The repository's ruleset "release tags reserved" (read by GET) restricts creating
  `refs/tags/v*` and `refs/tags/*/v*` to an organization admin, and excludes from that
  `v*-dev.*`, `v*-rc.*`, `*/v*-dev.*` and `*/v*-rc.*`, which any login with write access can
  create; the ruleset "tags immutable" forbids updating or deleting any tag. The workflow
  publishes nothing for a tag outside the reserved set **[Jeff]**.

Consequences for the next item, the driver's conversion, not decided here: it attaches by
the returned switch Ids; it reads again that the build switch is Private before it attaches
the build VM, and fails the build when the Id is gone; it sends `teardown_network` after a
`timeout`; its `reap` reads `teardown`'s `result`; and a network name outside decision 10's
pattern is refused or not sent.

## Tests

Tier 0, in `make test` on any OS, against the in-memory host:

- Use case 2, the request: for each member, each refusal of decisions 7 to 10 by its code,
  with the host untouched (the fake records no call): one byte over the cap; no newline
  within the cap; a value that is not an object; an unknown member; a member twice; a wrong
  type; `build_id` with `ping`; `network` with `teardown_network`; versions 2 and 4; an
  unknown `op`; build IDs and networks outside each pattern, one per length bound and one
  per class of character the pattern excludes, the builder's list; an empty `network`;
  `warden-abcdefgh`, `warden-abcdefgh-nat` and `buildwarden-hyperv-service` as networks.
  `warden-dev` passes.
- Use case 2, the answer: `ensure_network` on an empty host (creates the switch and the
  service's NAT; the answer is the fake's read-back, not the constants, shown by a fake that
  reads back another address); again (creates nothing); with a durable network whose NAT
  exists on another prefix (used, its prefix returned); with a network whose NAT is absent
  (`nat_unusable`, nothing created); with no network on a host that has another NAT, on the
  service's prefix and on another (`nat_unusable`, nothing created, the build switch
  included); the service's switch without its NAT; a NAT whose switch is absent, held
  twice, or External; a NAT with no address in its prefix, with two; a build switch of the
  wrong type, and held twice (`ambiguous_name`); the 65th build switch
  (`too_many_networks`), and an existing one at the cap (passes); a build switch that
  reads back as not Private after creation.
- Rollback: creation failing at each step (the NAT's switch, the address, the NAT, the
  read-back) leaves the fake host as it was, removes nothing the request did not create,
  and when a removal fails the message names what remains.
- Use case 3, teardown: absent; present and free (removed by Id, read again); attached to a
  running VM and to a stopped one (`in_use`, `attached` counted, nothing removed, `ok`
  false); not Private; held twice; a removal the host refuses (`host_failed`,
  `not_removed`); a second teardown (`absent`, `ok` true); and that no call names a NAT.
- One at a time: two `ensure_network` calls started together on an empty fake make one NAT.
- Time: against a fake host that blocks, the operation answers `timeout` at its limit, the
  rollback is bounded, the lock is free before the response is written, a client that
  never reads is closed after 5 seconds, a client that sends no complete line is closed
  after 5 seconds with no response and counted as `bad_request`, and a request whose
  client left while it waited makes no host call. A stop during an operation ends it at
  30 seconds with no rollback, one log entry and no response (decision 28).
- The names: every name and Id passed to the fake host in every test above matches
  decision 24's forms; a test fails on any other.
- Scripts are constants: the Windows host layer's script texts are Go constants in an
  untagged file, and its way of starting a script is behind a function a test replaces. Run
  on any OS for two different build IDs and networks, each operation hands over the same
  script text, byte for byte, and differs only in the variables; every variable a script
  reads has the prefix and is one the layer sets; every command in a script is
  module-qualified; and the environment handed over is exactly decision 25's.
- The log: refusals are counted into one entry a minute and operations capped, against a
  fake clock; host text is cleaned.
- The specification: every example in `v3.md` decodes and matches (decision 33).
- `ping`; the response caps; the cut of a long host error; the round trip of
  `internal/service/client` over an in-memory connection; the pure parts of `install` and
  `uninstall` (the order, what is removed on a refusal, the lines printed, and the
  directory removed when empty, left when not).

On Windows CI (the `test` job; the runner has PowerShell and no Hyper-V):

- The pipe, in process: the listener with decision 27's descriptor serves a request from
  the client package dialing with decision 27's mask; the DACL read back holds exactly the
  three principals, and for the two groups, bit by bit, the mask and none of create
  instance (`0x4`), write DAC and write owner; the pipe's type has the reject-remote flag;
  the client's impersonation level is anonymous. Over that same pipe, a test writes one
  raw request for each of `request_too_large`, `bad_request`, `version_mismatch` and
  `unknown_op` and reads its code: the `request` command cannot send these, so the native
  round does not show them, and they rest on tier 0 and on this test. (N3)
- The name already held: with a listener the test made under the name, the service's
  listen fails with its named error, and a client given the service's expected process id
  refuses before it sends, since the server is another process.
- The host layer's way of running a script, with real PowerShell and decision 25's
  environment: a constant script that echoes its variables returns each value byte for
  byte, for values across the byte classes the builder lists. This proves the passing of
  values as data, not the Hyper-V cmdlets.
- `install`'s check of a directory: a temporary directory with an entry that lets a
  non-administrator write, and one that is a link, are refused; one that only
  administrators can write passes.
- `main`: usage and exit 2; `version`; `run` from a shell refuses; `install` and `uninstall`
  themselves are not run on a runner.
- Use case 4: the `release-build` job builds the archive and its checksum on every pull
  request; the release workflow's tag check is a script with its own test: `service/v1.2.3`
  is accepted; `service/v1.2.3-dev.1`, `service/v1.2.3-rc.1`, `service/v1.2` and `v1.2.3`
  are refused.

On host `windows-hyperv`. Unattended, nothing of this runs (decision 37). Attended
(`/native attended windows-desktop`), at the pushed head after `make test` and `make build`
in the item's worktree, with `dist\warden-hyperv-service.exe` of that build and no other
binary. **[Jeff]** The round changes the machine outside the loop's checkout
and undoes every change it made; each case says who runs it and how it is undone. "Jeff"
is his elevated shell; "session" is the native session, non-elevated, a member of Hyper-V
Administrators. The session records every command, exit code and line of evidence. No
build runs on the machine during the round. A case that fails ends the round there, and
case 13 still runs: it is the round's one way out, after a pass or a failure.

1. Session. Before anything: `sc.exe qc WardenHyperV`, `Get-Service WardenHyperV`,
   `Get-NetNat`, `Get-VMSwitch` with Ids, `Get-VM` with Ids, `Get-LocalUser`, and whether
   the `BuildWarden` directory under Program Files exists and what it holds, recorded.
   Changes nothing. (N9)
2. Jeff. Use case 1, install: `dist\warden-hyperv-service.exe install` exits 0 with its
   lines; `sc.exe qc BuildWardenHyperVService` shows LocalSystem, automatic start and the
   quoted path under Program Files; `icacls` and the owner of the directory and the file
   agree with what install read; the printed hash equals `Get-FileHash` of `dist\`'s file;
   a second `install` is refused. Undone by case 13. (N1, N7)
3. Session. `request ping` exits 0 with the version; `sc.exe queryex
   BuildWardenHyperVService` non-elevated shows the process id the client compared. (N1, N3)
4. Session. Use case 2: `request ensure_network --build-id <a fresh ID>`. The answer's
   names, Ids and addresses equal what `Get-VMSwitch`, `Get-NetNat` and `Get-NetIPAddress`
   then show; the build switch is Private; the host vNIC found by the switch is `vEthernet
   (<NAT>)`. Again: nothing created. Which NAT branch the machine can show depends on what
   case 1 recorded, and the round says which it showed: with a durable network,
   `--network <its name>` returns its NAT, and the same request without `--network` is
   refused with `nat_unusable` and `Get-VMSwitch` and `Get-NetNat` are as before; with no
   NAT at all, the service's is created and `nat_created` is true. The branch not shown
   rests on tier 0. Undone by cases 6 and 13. (N2, N4, N6, N13)
5. Session. Use case 3 with a VM attached: a diskless VM (`New-VM -NoVHD`) with its adapter
   on the build switch; `request teardown_network` exits 1 with `in_use` and `attached` 1,
   and the switch is still there, the VM being stopped. Undone: the session removes the
   VM. (N5)
6. Session. Teardown without: `request teardown_network` exits 0 with `removed`,
   `Get-VMSwitch` no longer shows the switch, and the NATs are as they were; again:
   `absent`, exit 0. (N4, N10)
7. Session. Refusals over the real pipe: a build ID and a network outside their patterns
   each exit 1 with their codes, `Get-VMSwitch` is unchanged, and within two minutes the
   event log shows one entry counting them, with no request text. (N8)
8. Jeff. Names held twice: `ensure_network` for a fresh ID by the session; Jeff creates a
   second Private switch of that name (and records whether Windows allows it, and whether a
   name differing only in case is found); the session's `ensure_network` and
   `teardown_network` both answer `ambiguous_name` and both switches remain. Undone: Jeff
   removes both by Id. (N11)
9. Jeff, then session. What a member can do directly: the session, non-elevated, tries
   `New-VMSwitch`, `Rename-VMSwitch` and `Remove-VMSwitch` on a test switch Jeff made, and
   Jeff tries `Remove-VMSwitch` on a switch with a stopped VM's adapter attached; each
   result is recorded, not judged. Undone: Jeff removes the test switch and VM. (N10, N12)
10. Jeff. A non-member: from a local standard account in neither group, `request ping`
    exits 1 with Windows's access refusal. Undone: Jeff removes the account, if he made it
    for the case. (N3)
11. Session. The event log: the start, and one entry per operation of cases 4 to 8. (N8)
12. Jeff, then session. `Restart-Service BuildWardenHyperVService`, then `request ping`
    passes; `make build` in the worktree while the service runs succeeds and leaves the
    registered file's hash unchanged. (N7)
13. Jeff. Use case 1, uninstall, and the end state. First, Jeff removes, by Id, every VM
    and every switch, and by name every local account, that case 1 did not record and an
    earlier case has not already removed; the service's own NAT and its switch wait for
    the two printed commands. Then `uninstall` exits 0 with its lines: the service, the
    event source and the file `removed`, and the directory `removed`, or `left: not empty`
    when case 1 recorded files in it. `sc.exe qc`, the event source's key, the file and
    the directory agree; `request ping` exits 1 naming install; a second `uninstall` exits
    0. If this round created the service's NAT, Jeff removes it with the two printed
    commands. If case 1 recorded an empty `BuildWarden` directory, Jeff creates it again.
    Then the session repeats case 1's reads: `WardenHyperV`, the switches, the NATs, the
    VMs, the local accounts and the directory equal what case 1 recorded. When the round
    ended at a failure, a step here that cannot run is recorded with why, and the
    comparison is still made. (N7, N9)

The profile's check: `dist/wf native -check` on `windows-desktop` passes with the profile
of the branch (N14).

Unknowns. Each is inferred today and names where it is settled; if one fails where the fix
would change a decision above, it goes to Jeff as a question, not to the builder's
judgment.

- N1. The service control manager starts a file registered as `"<file>" run` with no
  account named, as LocalSystem, and it reaches Running and serves the pipe. Native.
- N2. Under LocalSystem, PowerShell started as decision 25 says loads the three modules,
  under the machine's execution policy, and does the work. Native.
- N3. Decision 27: a client connects with the mask; the DACL and the pipe's flags are as
  written; a non-elevated member can read the server's process id from the pipe and the
  service's from the service control manager; a non-member is refused. Windows CI, and
  native for the real accounts.
- N4. Creating and removing a Private switch, and creating the Internal switch, its address
  and the NAT, behave for the service as today's steps do, and the new vNIC ends with
  exactly one address in the prefix. Native.
- N5. `Get-VMNetworkAdapter -All` counts the adapter of a stopped VM. Native.
- N6. A host has one NAT in practice; the refusal of decision 17 leaves the host unchanged.
  Native where the machine has another NAT, else tier 0 only, and the round says so.
- N7. The known folder, the owner and DACL that `install` reads, the copy's hash, a rebuild
  beside it, and uninstall's removal of an image whose process has just exited. Native.
- N8. The event source's registration with a message file under the system directory, and
  its entries. Native.
- N9. The old service is as it was before and after the round. Native.
- N10. A switch is gone from `Get-VMSwitch` as soon as its removal returns; whether a
  switch with an adapter attached can be removed at all. Native.
- N11. Two switches can hold one name, and names match without regard to case. Native.
- N12. What a non-elevated member can do to a switch directly. Native, recorded.
- N13. The host vNIC found from a switch's Id is the interface `vEthernet (<name>)`. Native.
- N14. `sc.exe query vmms` exits non-zero where Hyper-V's service is absent, and zero on
  `windows-desktop`. Native, by `wf native -check`.
