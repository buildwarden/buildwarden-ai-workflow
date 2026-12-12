# driver-suite-tiers: macos-vz at 18bd36ff54f4

Machine macbook (Apple silicon, macOS 27.2, Go 1.26.5), attended session
macbook.attended-20261212T055721Z, 2026-12-11 (Pacific), Jeff at the Mac. buildwarden/buildwarden
feat/driver-suite-tiers at 18bd36ff54f46c8ace07cc5049d559d17d109655 (PR 183), worktree
`.scratch/buildwarden/buildwarden/driver-suite-tiers`, detached at origin, clean before and
after. `make build` there, exit 0, ending "Signed warden-driver-vz with virtualization
entitlement (identity: -)". The image is the one the Mac already had (`~/.cache/warden/images`,
active macos image); no prepare, no sudo. `$SP` below is `.scratch/dst` in the loop checkout.
The build project is a `build.sh` that runs `sw_vers`, `curl https://example.com/`, writes
`/tmp/out.txt` and `warden-io post /tmp/out.txt`.

## Case 1: describe - passes

`dist/warden-driver-vz describe`, exit 0: `"guest_os":["darwin"]`, `"image_os":["macos"]`,
`"default_image_os":"macos"`.

## Case 2: smoke - passes

`make driver-conformance DRIVER=dist/warden-driver-vz DRIVER_CONFORMANCE_FLAGS=--smoke`, exit 0.

```
run: smoke; guest darwin
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
skip static: relay shapes (DRV-71): the driver declares no compatible entry
ok   static: undeclared argument (DRV-C2, DRV-30, DRV-68)
ok   static: only the named file (DRV-C3)
ok   static: tables it does not own (DRV-C4, DRV-C5)
skip static: config file and key refused (DRV-C6, DRV-C7, DRV-68): the driver lists no key
skip static: relay keys refused (DRV-C13, DRV-C14, DRV-C15, DRV-C7): the driver lists none of the relay's keys
skip static: a listed key in another letter case (DRV-C12, DRV-C7): the driver lists no key
ok   static: reap with its config file gone (DRV-C10)
ok   static: probes (DRV-30, DRV-31)
ok   static: guests (DRV-84, DRV-30, DRV-31)
ok   static: unlisted commands (DRV-21, DRV-23)
ok   static: contract version (DRV-69)
ok   static: invalid request (DRV-70)
ok   static: reap of an unknown build (DRV-24)
ok   static: run with no start (DRV-50)
ok   static: image-list and doctor (DRV-25, DRV-26)
skip static: ext with no request (DRV-34): ext is not listed
ok   lifecycle[darwin]: probe (DRV-30, DRV-32, DRV-33, DRV-84)
ok   lifecycle[darwin]: sequence (DRV-16, DRV-20, DRV-39, DRV-42, DRV-44, DRV-45, DRV-46, DRV-47, DRV-49)
ok   lifecycle[darwin]: success (DRV-14, DRV-15, DRV-43, DRV-45)
ok   lifecycle[darwin]: stop (DRV-24, DRV-49)
ok   lifecycle[darwin]: kill (DRV-24, DRV-61, DRV-C10)
guest darwin: pass
```

Static: 15 ok (`guests (DRV-84, DRV-30, DRV-31)` among them), 5 skip; lifecycle the five smoke
cases, each `lifecycle[darwin]` ok.

## Case 3: qualification - passes

`make driver-conformance DRIVER=dist/warden-driver-vz`, no `DRIVER_CONFORMANCE_FLAGS`, exit 0,
1 min 54 s. First line `run: qualification; guests darwin`. Static: 15 ok, 5 skip, the same
skips as k2-vz-binary's case 3 (relay shapes, config file and key, relay keys, letter case, ext)
plus the new `guests` ok. Lifecycle, every line `lifecycle[darwin]`:

```
ok   lifecycle[darwin]: probe (DRV-30, DRV-32, DRV-33, DRV-84)
ok   lifecycle[darwin]: sequence (DRV-16, DRV-20, DRV-39, DRV-42, DRV-44, DRV-45, DRV-46, DRV-47, DRV-49)
ok   lifecycle[darwin]: success (DRV-14, DRV-15, DRV-43, DRV-45)
ok   lifecycle[darwin]: inputs (DRV-45)
ok   lifecycle[darwin]: failure (DRV-45)
ok   lifecycle[darwin]: stop (DRV-24, DRV-49)
ok   lifecycle[darwin]: end of input (DRV-50, DRV-51)
ok   lifecycle[darwin]: orphaned (DRV-51)
ok   lifecycle[darwin]: kill (DRV-24, DRV-61, DRV-C10)
ok   lifecycle[darwin]: reap (DRV-24)
ok   lifecycle[darwin]: diagnostics (DRV-45)
ok   lifecycle[darwin]: two at once (DRV-45)
skip lifecycle[darwin]: clean (DRV-27, DRV-55, DRV-58): clean is not listed
ok   lifecycle[darwin]: keep (DRV-24, DRV-49)
skip lifecycle[darwin]: shell (DRV-28, DRV-53, DRV-65, DRV-66): capabilities.shell is false
skip lifecycle[darwin]: exited (DRV-48): capabilities.exited is false
ok   lifecycle[darwin]: doctor (DRV-25)
guest darwin: pass
```

14 ok, the same 14 as k2-vz-binary's evidence; `clean`, `shell` and `exited` skip themselves;
last line `guest darwin: pass` with nothing after it.

## Case 4: not run - passes

`go build -o $SP/bin/driver-conformance ./conformance/driver/cmd/driver-conformance` and
`CGO_ENABLED=1 go build -o $SP/unsigned/warden-driver-vz ./cmd/warden-driver-vz` (not signed:
`codesign -d --entitlements -` prints only `Executable=...`). With `TMPDIR=$SP/tmp`, empty:
`$SP/bin/driver-conformance --driver $SP/unsigned/warden-driver-vz`, exit 3. Static 15 ok, 5 skip;
then:

```
run: qualification; guests darwin
skip lifecycle[darwin]: probe (DRV-30, DRV-32, DRV-33, DRV-84): the driver refused the guest's probe: vz driver requires warden-driver-vz to be signed with the com.apple.security.virtualization entitlement; sign it: codesign --sign - --entitlements entitlements.plist .scratch/dst/unsigned/warden-driver-vz (make build does this)
guest darwin: not run: vz driver requires warden-driver-vz to be signed with the com.apple.security.virtualization entitlement; sign it: codesign --sign - --entitlements entitlements.plist .scratch/dst/unsigned/warden-driver-vz (make build does this)
```

`$SP/tmp` has 0 entries afterwards. (A first attempt named the copy
`warden-driver-vz-unsigned`; `declarations` then failed on DRV-1, the file name, as it should,
and exit was 1. Not a finding: the case asks for a copy of the driver, so the copy keeps its
name.)

## Case 5: warden - passes

| Command | Exit | Seen |
|---|---|---|
| `dist/warden build --driver vz --script $SP/proj/build.sh -o $SP/out-default $SP/proj` | 0 | `ProductVersion: 27.2.1`, `curl 200`, `artifact stored: out.txt (6 bytes)`, `warden: build SUCCEEDED` |
| `dist/warden inspect $SP/out-default` | 0 | `LEDGER ... ✅`, `ENVIRONMENT vm-disk-chain/v1 payload verified`, `vz macos/arm64`, `SIGNATURES: ✅ All 14 signatures valid`, `COMPLETENESS: ✅ All channels closed` |
| the same build with `--guest-os darwin`, `-o $SP/out-darwin` | 0 | the same lines, `build SUCCEEDED` |
| `dist/warden inspect $SP/out-darwin` | 0 | the same: 14 signatures valid, all channels closed |
| `dist/warden build --driver vz --guest-os linux ... -o $SP/out-linux` | 1 | `[warden] ERROR: invalid --guest-os "linux" (driver "vz" takes darwin)`; no `$SP/out-linux` |
| `dist/warden build --driver vz --guest-os windows ... -o $SP/out-windows` | 1 | `[warden] ERROR: invalid --guest-os "windows" (driver "vz" takes darwin)`; no `$SP/out-windows` |

Two earlier attempts at the builds were the session's own mistakes, not the branch's: the first
`build.sh` wrote `out.txt` to the guest's working directory, which is read-only (`Read-only file
system`, build exit 1, its ledger still verified: 11 signatures, all channels closed), and the
`--guest-os darwin` run was passed as one argument by zsh (`unknown flag --guest-os darwin`).
Both were rerun as above.

## After

No `Virtualization` or `warden` process of this session left; `dist/warden clean --driver vz`:
`Nothing to clean.` Free disk 1.3 TiB.
