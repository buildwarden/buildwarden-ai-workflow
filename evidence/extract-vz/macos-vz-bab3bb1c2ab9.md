# extract-vz: validate/macos-vz at buildwarden-driver-vz bab3bb1c2ab9

Session `macbook.attended-20261217T230655Z` (attended), worker
`host:macos-vz/macbook.attended-20261217T230655Z`, 2026-12-17. Mac, Apple
silicon (arm64), macOS guest image `macos-0181f7e0b146845c` active
(UniversalMac_27.2.1_26B131). Worktrees, detached at the heads build and
review passed at:

- `.scratch/buildwarden/buildwarden-driver-vz/extract-vz` at
  `origin/feat/extract-vz` = `bab3bb1c2ab9` ("Lint with golangci-lint itself,
  and check make build's refusal in CI"). Kit pin
  `github.com/buildwarden/buildwarden v0.7.0-dev.6.0.20261216234044-d02855517fb2`.
- `.scratch/buildwarden/buildwarden/extract-vz` at `origin/feat/extract-vz` =
  `43a8ad4aa175` ("Freeze the vz driver's copy; point the book to its
  repository"): documents only (AGENTS.md, CONTRIBUTING.md and five book
  pages), nothing a host builds or runs.

Commands are run from the loop checkout's root; `W` stands for the driver
worktree, `C` for `.scratch/cases-extract-vz`. Before the cases: `which -a
warden-driver-vz warden` found neither on `PATH`. A
`com.apple.Virtualization.VirtualMachine` process, pid 81976, started
15:08:01 (finch's VM, restarted before this session), is present throughout
and is not this step's.

Result, first session: **step given back**. Cases 1, 2, 4, 5 and 6 showed
what the design expects. Case 3 needs `sudo`, which that session could not
run; the design says such a session gives the step back.

Result, second session (`macbook.attended-20261218T002932Z`, below): Jeff ran
case 3's `sudo` prepare at the Mac, and the build from the refreshed image
passed. **Every case passes** at `bab3bb1c2ab9`.

## Case 1: build, test, lint — as expected

```
make -C W build                                  # exit 0
CGO_ENABLED=1 go build -o dist/warden-driver-vz ./cmd/warden-driver-vz
Signed warden-driver-vz with virtualization entitlement (identity: -)
CGO_ENABLED=0 go build -o dist/warden github.com/buildwarden/buildwarden/cmd/warden
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o dist/warden-relay-darwin-arm64 github.com/buildwarden/buildwarden/cmd/relay
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o dist/warden-io-darwin-arm64 github.com/buildwarden/buildwarden/cmd/warden-io

make -C W test                                   # exit 0
ok  github.com/buildwarden/buildwarden-driver-vz/cmd/warden-driver-vz  1.452s
ok  github.com/buildwarden/buildwarden-driver-vz/internal/vz           0.447s

go test -count=1 -v -run 'TestHostProcesses|TestReapLiveProcesses|Main' ./...   # in W, exit 0
--- PASS: TestCommandsRunOnMainsGoroutine (0.03s)   (probe, run, doctor, image-prepare)
--- PASS: TestHostProcesses (0.00s)
--- PASS: TestReapLiveProcesses (0.15s)

make -C W lint                                   # exit 0: 0 issues.
GOOS=darwin make -C W lint                       # exit 0: 0 issues.
GOOS=windows make -C W lint                      # exit 0: 0 issues.
GOOS=linux make -C W lint                        # exit 0: 0 issues.
(golangci-lint 2.14.0 on this Mac; CI pins 2.15.0)

sh -c "cd W && codesign -d --entitlements - dist/warden-driver-vz 2>&1 | grep -q com.apple.security.virtualization"
                                                 # exit 0 (the profile's native check)
codesign -d --entitlements - W/dist/warden       # Executable=... only: no entitlement
go version -m W/dist/warden
	path	github.com/buildwarden/buildwarden/cmd/warden
	mod	github.com/buildwarden/buildwarden	v0.7.0-dev.6.0.20261216234044-d02855517fb2
	build	CGO_ENABLED=0
go version -m W/dist/warden-driver-vz
	path	github.com/buildwarden/buildwarden-driver-vz/cmd/warden-driver-vz
	build	CGO_ENABLED=1

W/dist/warden driver list                        # exit 0
vz              .../extract-vz/dist/warden-driver-vz  beside warden
(container * not found: no container driver beside this warden; qemu,
hyperv, firecracker linked)

W/dist/warden-driver-vz describe                 # exit 0
"bug_url":"https://github.com/buildwarden/buildwarden-driver-vz/issues/new"
```

Observation, not a case: `go version -m` stamps the driver with
`vcs.revision=afc69e1fd918...`, the loop checkout's HEAD, not the worktree's
`bab3bb1`: the worktree is nested inside the loop checkout. It does not
affect the binary's behaviour.

## Case 2: a build — as expected

`C/script/build.sh`: `curl -fsSL -o /tmp/releases.yaml
https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml`,
`wc -c`, `sw_vers -productVersion`, `echo "vz build ok"`.

```
W/dist/warden doctor --driver vz                 # exit 0
vz prepared macOS image (warden-boot): link-channel stamp current
relay resolvers: 8.8.8.8, 8.8.4.4, 1.1.1.1 (from /etc/resolv.conf)
ok

W/dist/warden build --driver vz --script C/script/build.sh -o C/out/build1 --timeout 15m C/script
                                                 # exit 0
    4191 /tmp/releases.yaml
27.2.1
vz build ok
warden: build SUCCEEDED (output: .scratch/cases-extract-vz/out/build1)

W/dist/warden inspect C/out/build1               # exit 0
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    vz macos/arm64
    disk     disk.img  64.0 GB  sha256:4e484df1eef9  prepared by warden dev from 1 input(s)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml (4191 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed

C/out/build1/driver.json
  "name": "vz", "version": "dev", "contract": 1,
  "path": ".../extract-vz/dist/warden-driver-vz",
  "sha256": "c963f83f67848bc18e72a40387ac5d46da4866e53dee0d51d97974b3dc087ce9",
  "found": "beside-warden", "shadowed": []
shasum -a 256 W/dist/warden-driver-vz            # c963f83f6784...087ce9, the same
```

## Case 3: image prepare — not run

`sudo dist/warden image prepare --driver vz` needs `sudo`, which this session
cannot use. The design: "A session that cannot run `sudo` gives the step back
with the reason." The existing image was built from (`prepared by warden
dev`), but not refreshed by this driver, so `warden-io` from beside the moved
driver was not installed or exercised.

## Case 4: ends — as expected

`C/long/build.sh` prints `long build started` and sleeps 300 s. Processes
listed with `ps -A -ww -o pid,ppid,lstart,args`, filtered to `dist/warden `,
`warden-driver-vz`, `warden-relay-`, `warden-vz-` and
`Virtualization.VirtualMachine`; work directories with `find $TMPDIR /tmp/
-maxdepth 1 -name 'warden-vz-*'`.

(a) `kill -9` of warden mid-build:

```
W/dist/warden build --driver vz --script C/long/build.sh -o C/out/kill-warden --timeout 15m C/long &
before: warden 84120, warden-driver-vz run 84128 (ppid 84120),
        .../T/warden-vz-02aaermm-2975334219/warden-relay-02aaermm 84133 (ppid 84128),
        VirtualMachine 84134
kill -9 84120                                    # exit 0; warden status 137
after 4 s: only pid 81976 (not this step's); no warden-vz-* directory
```

(b) `kill -9` of the driver alone:

```
before: warden 84215, warden-driver-vz run 84223, warden-relay-ne8cpsub 84228, VirtualMachine 84229
kill -9 84223                                    # exit 0; warden exit 1
Removing /var/folders/.../T/warden-vz-ne8cpsub-3124526579
[warden] warning: the driver's teardown failed: driver defect: the driver "vz" (.../extract-vz/dist/warden-driver-vz) ended with neither stopped nor failed
warden: build FAILED
[warden] ERROR: build failed: lost the connection to the relay
after: only pid 81976; no warden-vz-* directory
```

The same lines as k2-vz-binary's (b).

(c) the driver stopped, warden killed, `warden clean`. As written (`kill
-STOP` driver 84281, then `kill -9` warden 84273), the driver, relay and VM
were gone 5 s later and only the work directory `warden-vz-if4sp86a-*` was
left; `warden clean --driver vz` exit 0, `Removing .../warden-vz-if4sp86a-...`,
`Removed 3 resource(s).` (with case (a)'s build record), a second clean
`Nothing to clean.`. A rerun with `ps -o pid,ppid,pgid,stat` showed why:
warden 84337 in pgid 84336, the driver 84345 and its relay 84350 in their own
pgid 84345, the driver `TN` after STOP; killing warden orphans that group
while it holds a stopped process, so the kernel sends SIGHUP then SIGCONT and
the driver ends; both gone within 1 s (k2-vz-binary's evidence records the
same, its (d)). That rerun's directory `warden-vz-ly2zc95p-*` was removed by
the next clean. So the case was run as k2-vz-binary's (d'): warden killed
first, the driver stopped once warden had exited:

```
W/dist/warden build --driver vz --script C/long/build.sh -o C/out/stop-driver3 --timeout 15m C/long &
kill -9 <warden>; wait                           # status 137
kill -STOP 84425                                 # exit 0
before clean: 84425 ppid 1 pgid 84425 TN warden-driver-vz run;
              warden-relay-2qh24wut 84430 (ppid 84425); VirtualMachine 84431;
              work directories warden-vz-2qh24wut-9851655 and warden-vz-ly2zc95p-433448780
W/dist/warden clean --driver vz                  # exit 0
Cleaning up after build 2qh24wut (vz)
Removing the build's driver, process 84425 (.../extract-vz/dist/warden-driver-vz)
Removing the build's relay, process 84430 (.../T/warden-vz-2qh24wut-9851655/warden-relay-2qh24wut)
Removing /var/folders/.../T/warden-vz-2qh24wut-9851655
Cleaning up after build ly2zc95p (vz)
Removing /var/folders/.../T/warden-vz-ly2zc95p-433448780
Removed 6 resource(s).
after: only pid 81976; no warden-vz-* directory
W/dist/warden clean --driver vz                  # exit 0
Nothing to clean.
```

## Case 5: the suite — as expected

```
make -C W driver-conformance                     # exit 0, 15:12:45 to 15:14:38; no DRIVER_CONFORMANCE_FLAGS
go tool driver-conformance --driver dist/warden-driver-vz
run: qualification; guests darwin
static: 15 ok; skip relay shapes (no compatible entry), config file and key
  refused (lists no key), relay keys refused (lists none), letter case (no
  key), ext with no request (ext not listed)
ok   lifecycle[darwin]: probe, sequence, success, inputs, failure, stop,
     end of input, orphaned, kill, reap, diagnostics, two at once, keep, doctor
skip lifecycle[darwin]: clean (not listed), shell (capabilities.shell false), exited (capabilities.exited false)
guest darwin: pass
```

No process of the suite's left after it (only pid 81976).

## Case 6: comparison with buildwarden at the pin — as expected

`C/pin`: a worktree of buildwarden at the pin `d02855517fb2`, `make -C C/pin
build` exit 0 (`Signed warden-driver-vz with virtualization entitlement
(identity: -)`). Each command run with `--color never` by both wardens, on
the same Mac and cache:

| Command | Item / pin exit | Seen |
|---|---|---|
| `doctor --driver vz` | 0 / 0 | identical |
| `image list` | 0 / 0 | identical (vz active `macos-0181f7e0b146845c`, older `macos-a139c218a2010753`, three qemu) |
| `image verify --driver vz` | 0 / 0 | identical (8 `ok`) |
| `driver list` | 0 / 0 | differs in paths and in what is beside warden: the pin's `dist/` has `warden-driver-container`, so container is found there and not beside the item's warden |

```
C/pin/dist/warden build --driver vz --script C/script/build.sh -o C/out/build-pin --timeout 15m C/script
                                                 # exit 0
diff of its output with case 2's: only the output path in the SUCCEEDED line
C/pin/dist/warden inspect C/out/build-pin        # exit 0; diff with case 2's
  inspect, hex digests and timestamps masked: none
C/out/build-pin/driver.json: path .../pin/dist/warden-driver-vz,
  sha256 695e7e59...f3ed9, found beside-warden
C/pin/dist/warden-driver-vz describe: "bug_url":"https://github.com/buildwarden/buildwarden/issues/new"
```

They differ only in paths, digests and the bug address.

## Left behind

None of this step's: no `warden-driver-vz`, relay, `warden-vz-*` directory
or VM process (pid 81976 predates the step); a final `warden clean --driver
vz` says `Nothing to clean.`. Scratch output `C` removed at the end; the
worktrees stay, clean.

## Case 3, second session: image prepare — as expected

Session `macbook.attended-20261218T002932Z` (attended), worker
`host:macos-vz/macbook.attended-20261218T002932Z`, 2026-12-17, same worktree,
still `bab3bb1c2ab9` = `origin/feat/extract-vz`, clean, with the `dist/` the
first session's `make build` made (15:09). `C` here is
`.scratch/cases-extract-vz-c3`.

Jeff, at the Mac, from the driver worktree:

```
sudo ./dist/warden image prepare --driver vz        # exit 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Refreshing boot agent on /Users/jeff/.cache/warden/images/macos-0181f7e0b146845c
Hashing disk.img...
Hashing aux-storage...
Hashing hardware-model...
Hashing machine-id...
warning: the active macOS image is macOS 27.2.1 (26B131); macOS 27.3 (26C62) is available. To update (about 25 GB, 15 minutes): sudo warden image prepare --driver vz --update
Base image ready: /Users/jeff/.cache/warden/images/macos-0181f7e0b146845c
```

The active image was refreshed in place: `disk.img` modified 16:25:01, beside a
new `link-channel` (16:25:26); `aux-storage`, `hardware-model` and
`machine-id` unchanged (Nov 11). `dist/warden-io-darwin-arm64` beside the
driver: sha256 `9b7b0482af17...`.

```
W/dist/warden image list --driver vz      # exit 0
vz      macos    .../images/macos-0181f7e0b146845c  active  UniversalMac_27.2.1_26B131_Restore.ipsw
vz      macos    .../images/macos-a139c218a2010753  older   UniversalMac_27.2_26B123_Restore.ipsw
W/dist/warden image verify --driver vz    # exit 0, every vz entry ok
W/dist/warden build --driver vz --script C/proj/build.sh -o C/out C/proj    # exit 0
ProductVersion:		27.2.1
curl 200
artifact stored: out.txt (6 bytes)
warden: build SUCCEEDED (output: .../cases-extract-vz-c3/out)
W/dist/warden inspect C/out               # exit 0
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    vz macos/arm64
    disk     disk.img  64.0 GB  sha256:4f64f956c57e  prepared by warden dev from 1 input(s)
    nvram    aux-storage  32.0 MB  sha256:24f2aa83611e  prepared by warden dev from 1 input(s)
    platform hardware-model  132 B  sha256:976e66740c64  prepared by warden dev from 1 input(s)
    platform machine-id  60 B  sha256:dc388cdbcd38  prepared by warden dev from 1 input(s)
  SIGNATURES: ✅ All 14 signatures valid
  COMPLETENESS: ✅ All channels closed
```

The disk's digest is `4f64f956c57e`, where case 2's build in the first session
recorded `4e484df1eef9`: the prepare rewrote the disk, installing the
`warden-io` beside the moved driver. `C/out/driver.json`: path
`W/dist/warden-driver-vz`, sha256 `c963f83f6784...` (= `shasum -a 256` of the
file), `found: beside-warden`. `C/proj/build.sh` runs `sw_vers`, `curl
https://example.com/`, writes `/tmp/out.txt` and `warden-io post`s it.

After: `warden clean --driver vz` says `Nothing to clean.`; the only
`com.apple.Virtualization.VirtualMachine` process, pid 2335 (started 16:16:15),
is finch's VM, restarted by extract-container's cases; `C` removed.
