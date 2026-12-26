# driver-statement-vz: validate/macos-vz at driver-vz e186b47a7435

Session `macbook.attended-20261226T223641Z`, 2026-12-26, in the Claude desktop app over Remote Control; nothing needed
Jeff. Mac, Apple M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached and clean at the
pushed heads, which had not moved at the end. No sudo, no install, no privacy setting changed.

- buildwarden-driver-vz `e186b47a743500408f0da068abb66f572048e208` (PR 5), kit pin `v0.7.0-dev.8.0.20261226221036-00d479da2c8b`

Everything ran from Terminal, from a script the session opened with `open -g -a Terminal`;
no prompt had to be answered. The container driver's suite ran on finch at the same time.

## Result: **pass**

The scope is the item's note, "Native round, macos-vz": cases 1, 2 and 5 of AGENTS.md. Cases 3,
4 and 6 to 12 were not run. The build used the image already prepared.

| Case | Seen |
|---|---|
| 1 build, test, lint | each exit 0: 5 packages ok, none cached; 0 lint issues; the virtualization entitlement on the driver, none on warden; `driver list` shows vz beside warden |
| 1 describe | exit 0, below: host `darwin/arm64`, guests `["vm:darwin/arm64"]`, no `external` |
| 2 a build | exit 0 in 13 s; inspect exit 0, 11 signatures valid, all channels closed; driver.json `beside-warden`, its digest the binary's; relay 1.0.0-dev.1 |
| 5 the suite | `make driver-conformance`, no flags: exit 0, 123 s, 35 ok, `guest darwin: pass`; skipped as not declared: ext, clean, shell, exited; no driver, VM or work directory left |

```json
{"spec_version":[1],"name":"vz","version":"dev","vendor":"buildwarden","bug_url":"https://github.com/buildwarden/buildwarden-driver-vz/issues/new","host":"darwin/arm64","guests":["vm:darwin/arm64"],"commands":["run","reap","doctor","image-prepare","image-list","image-verify"],"capabilities":{"shell":false,"keep":"stopped","exited":false,"containerfile":"ignore","image_os":["macos"],"default_image_os":"macos","relay_shapes":["linux-vm/v1"]},"flags":[{"name":"update","value":false,"commands":["image-prepare"],"usage":"move to the newest supported OS release: restore it, or refresh it when already prepared"}],"keys":[{"key":"driver.relay_source","type":"string","commands":["run","doctor"],"usage":"where the relay's release comes from, a path or an https URL (default https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/)"},{"key":"driver.relay_shapes","type":"array","commands":["run","doctor"],"usage":"what to take from the relay's release, in order (default [\"linux-vm/v1\"], the one entry this driver runs)"},{"key":"driver.relay_verify","type":"string","commands":["run","doctor"],"usage":"what to check of the relay's release: none (default), manifest or sha256:\u003chex\u003e"},{"key":"driver.relay_memory_mb","type":"integer","commands":["run","doctor"],"usage":"the relay VM's memory in MiB (default and least: what the relay's release states)"},{"key":"driver.relay_cpus","type":"integer","commands":["run","doctor"],"usage":"the relay VM's CPUs, from 1 (default 4, or half this Mac's, rounded up, whichever is lower)"}],"ext":[]}
```

```
Sat Dec 26 22:39:39 UTC 2026
## 1
== mbuild: exit 0 in 3s; VMs seen 0
== mtest: exit 0 in 4s; VMs seen 0
   test ok 5 fail 0 cached 0
== mlint: exit 0 in 2s; VMs seen 0
go vet ./...
golangci-lint run
0 issues.
	[Key] com.apple.security.virtualization
	[Value]
		[Bool] true
warden entitlement lines 0
describe 0

NAME            RUNS                                                                                                               FOUND
container    *  -                                                                                                                  not found
qemu            (linked into warden)                                                                                               linked
vz              ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/driver-statement-vz/dist/warden-driver-vz  beside warden
hyperv          (linked into warden)                                                                                               linked
firecracker     (linked into warden)                                                                                               linked
the selected driver cannot be used: driver "container" not found (searched PATH, then ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/driver-statement-vz/dist, where warden is installed)
ls: ~/Library/Caches/warden/relay: No such file or directory
## 2
== dl1: exit 0 in 13s; VMs seen 2
   Downloading lines 1
   inspect exit 0:  SIGNATURES: ✅ All 11 signatures valid; COMPLETENESS: ✅ All channels closed;
   relay.log: relay 1.0.0-dev.1 started: mode vm; claim_token values: 0; placeholders 0
{
  "name": "vz",
  "version": "dev",
  "contract": 1,
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/driver-statement-vz/dist/warden-driver-vz",
  "sha256": "e9199e4d79600b6c9b37dc560539869f8a8421e12a0074042d7908fbc04b3416",
  "found": "beside-warden",
  "shadowed": []
}
e9199e4d79600b6c9b37dc560539869f8a8421e12a0074042d7908fbc04b3416  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/driver-statement-vz/dist/warden-driver-vz
warden: build SUCCEEDED (output: out/dl1)
## 5
== conformance: exit 0 in 123s; VMs seen 4
run: qualification; guests darwin
ok   static: statement (DRV-36, DRV-37)
skip static: ext with no request (DRV-34): ext is not listed
skip lifecycle[darwin]: clean (DRV-27, DRV-55, DRV-58): clean is not listed
skip lifecycle[darwin]: shell (DRV-28, DRV-53, DRV-65, DRV-66): capabilities.shell is false
skip lifecycle[darwin]: exited (DRV-48): capabilities.exited is false
guest darwin: pass
   ok 35
   end: driver run 0; VMs 0; work dirs 
Sat Dec 26 22:42:04 UTC 2026

### net before 22:39:39Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
### net after 22:42:04Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```
