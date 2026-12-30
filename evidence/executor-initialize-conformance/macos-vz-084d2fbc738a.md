# executor-initialize-conformance: validate/macos-vz at buildwarden 084d2fbc738a, driver-vz 8fa5220b2c50

Session `macbook.attended-20261230T164446Z`, 2026-12-30 16:45 to 18:00Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple
M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached and clean at the pushed heads, which had not moved at the end:

- buildwarden `084d2fbc738a2b3c090a9b65ff284b3884179388` (PR 226)
- buildwarden-driver-vz `8fa5220b2c505d7dec3abecaeb2b291246e2be41` (PR 9)
- buildwarden-specs `144c4ab696eec161fa356505f531a01e1988b41c` (PR 37): no case of the design runs in it here

No sudo, no setting changed on the Mac.

## Result: **pass**

The design's eight cases, and AGENTS.md's fifteen but two that do not apply to an unattended session here: 3 (`image prepare` as root,
which needs `sudo`) and 14 (a release's file: PR 9 has no `release` label).

| The design's case | Seen |
|---|---|
| 1 build | `make build`, `test-assets`, `test` (uncached), `lint`: each exit 0 |
| 2 trust | With every certificate variable unset, `nscurl` prints example.com's page and `go get rsc.io/quote@v1.5.2` succeeds, in each of: the active image as it is (the agent the driver carries, the old boot script); a clone with that agent and the new script; a clone with this item's agent and the new script. In all three `security verify-cert` passes and the System keychain has the relay's certificate |
| 3 trust made to fail | (a) directory renamed: the driver's error, exit 1, no script. (b) this item's agent with the driver of `47b7377`: `macOS does not trust the relay's certificate`, exit 1, no script |
| 4 interrupted | `kill -INT` warden, `kill -9` the driver, `kill -9` its group, each as soon as `mnt` was there: nothing left. The clone was not mounted yet then, so each again once its Data volume was mounted, the last with warden killed too: that one left a disk, two mounts and a work directory, and one `warden clean` removed them |
| 5 two together | both pass; both clones were attached at the same moment |
| 6 the same `--output` | with `--no-compress`, both pass, each with its own certificate |
| 7 the suite | `make driver-conformance DRIVER=<vz>/dist/warden-driver-vz` in buildwarden's worktree: exit 0, `guest darwin: pass`; skipped as not declared: clean, shell, exited |
| 8 the image | the digest of the active image's `disk.img` is the same before and after |

| AGENTS.md's other cases | Seen |
|---|---|
| 4 ends | nothing left after any; the second clean removes nothing |
| 6 comparison | doctor, list and verify are the same; build differs in paths and one new line, note 1 below |
| 7 the build link | exit 0, 129 s, no line fails; "each part DRV-79 rests on, broken" is not applicable, by construction |
| 8 the relay's release | `Downloading` in the first build only; no token in relay.log; `manifest` builds; a wrong digest is refused with no VM; empty initramfs and reset, three times each: about 1 s, one panic, two boots |
| 9 throughput | medians 28.48 s (this driver, 5 runs) and 33.31 s (the copy at the pin, 5 runs that ended); note 4 |
| 10 `upstream_allow` | listed: 200 and in the ledger; not listed: 502 and the listener sees nothing |
| 11 launchd | the agent's build passes, exit 0 in 14 s; the agent is removed |
| 12 size | 524288K and 4 CPUs with nothing set; 1048576K and 2 when set, and that build passes; 256 MiB, 999 and 0 CPUs refused with no VM |
| 13 one file | the lone driver's doctor and build pass with no `go` on PATH; the embedded file is whole; `image prepare` is refused only for want of root; plain `go build` drivers are refused, unsigned and signed |

## The two assumptions

- **f17: `hdiutil` removes its mount points under `-mountroot` on detach. It does.** The mount root of each clone made here had 12 entries
  while attached and 0 after the detach. In the driver, `os.Remove(mnt)` would end a build if it did not; every build passed.
- **A plain build with the agent the driver carries passes as well as one with the new agent.** It does: case 2, first and third.

## Notes, none a failure

1. Every build prints `the image has trust settings of its own: in this build the relay's certificate takes their place`. The prepared
   image's own `Admin.plist` has an empty `trustList`: macOS made it, and nobody's settings are lost. The older image prints it too.
2. f16: the one older image kept here, macOS 27.2, passes case 2's script. Nothing older than 27.2 was tried.
3. With the trust in place most builds end with 1 or 2 unclosed channels to Apple's hosts (`gsp57-ssl-background.ls.apple.com`,
   `ocsp2.apple.com`), as the design and the guide say.
4. Two of the pin's seven throughput runs, the old copy's and not this driver's, hung and ended at the 15 minute limit (`build FAILED: timed
   out after 15m0s (--timeout)`), with no transfer time printed. The cause is not known. This driver's five all passed.
5. macOS 27.2.1 prints `hdiutil: WARNING: 'hdiutil attach -nobrowse ...' is deprecated. Please use 'diskutil image attach ...'`, and the like
   for `detach`. Both work; a later macOS may drop them.
6. `image verify` exits 1 once after this round's clones were removed, and 0 the next time, as in earlier rounds.

`part1`:

```
Wed Dec 30 16:49:03 UTC 2026
77af4f8b24383ca97094a78dff4205455037ccf97f0deddfc7c6ec72d7339a6c  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden
5a6781dfb0e720705763eb1effbfb6930fac1a4c1a8c874f41d97d398dae0a0d  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  warden-io-pin
cea0de8a47d23449cb6757bc7545111ca4a1a9ae5d3abdfdef45ca5bfb34a358  warden-io-branch
######## a plain build from the active image, the agent the driver carries
$ warden build --driver vz --script t.sh  : exit 0 in 33s
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: --driver; guest: the driver's first)
[warden] the image has trust settings of its own: in this build the relay's certificate takes their place
27.2.1
Wed Dec 30 08:49:27 PST 2026
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  /usr/local/bin/warden-io
exec "$AGENT" initialize --gateway="$GW" --ip="$SELF"
unsetting: SSL_CERT_FILE HEX_CACERTS_PATH CURL_CA_BUNDLE REQUESTS_CA_BUNDLE MAVEN_OPTS PIP_CERT CARGO_HTTP_CAINFO NIX_SSL_CERT_FILE GRADLE_OPTS NODE_EXTRA_CA_CERTS
variables left that name a certificate file: 0
nscurl: the page: <title>Example Domain
go: added golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c
go: added rsc.io/quote v1.5.2
go: added rsc.io/sampler v1.3.0
go get exit 0
...certificate verification successful.
verify-cert exit 0
in the System keychain: SHA-256 hash: 57CB9CBB2553D8D68490624B5BC68FAB9389083B60F4F60BBA33A61F7834EBD1
SHA256 Fingerprint=57:CB:9C:BB:25:53:D8:D6:84:90:62:4B:5B:C6:8F:AB:93:89:08:3B:60:F4:F6:0B:BA:33:A6:1F:78:34:EB:D1
-rw-r--r--  1 root  wheel  323975 Dec 30 08:49 /etc/ssl/cert.pem
script ends, fail=0
warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-macos-vz/eic2/out/plain)
✅ UNCLOSED POST https://gsp57-ssl-background.ls.apple.com/dispatcher.arpc (0 bytes)
✅ UNCLOSED GET https://ocsp2.apple.com/ocsp03-devid08/MEcwRTBDMEEwPzAHBgUrDgMCGgQUM4HR79tosIUhTS7vr4xKaWQ8KmwEFFcX7aLP3HyYoRDg%2FL6HLSzy4xdUAggLSpq2
  SIGNATURES: ✅ All 195 signatures valid
  COMPLETENESS: ❌ 2 unclosed channels
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz",
  "sha256": "5a6781dfb0e720705763eb1effbfb6930fac1a4c1a8c874f41d97d398dae0a0d",
  "found": "beside-warden",
part1.sh: line 4:  9214 Terminated: 15          for k in $(seq 1 3000);
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
part1.sh: line 6:  9212 Terminated: 15          ( for k in $(seq 1 3000);
do
    for d in "$TD"/warden-vz-*/mnt;
    do
        [ -d "$d" ] && echo "$(ls -A "$d" 2>/dev/null | wc -l | tr -d ' ')";
    done; sleep 0.02;
done | uniq -c > logs/mnt-watch.txt )
######## the agent the driver carries, with the new boot script (a clone)
clone c2: attach exit 0; under the mount root: 12 entries
e12a522f2c26
detach exit 0; under the mount root now: 0 entries
$ warden build --driver vz --image <clone>/disk.img --script t.sh  : exit 0 in 45s
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: --driver; guest: the driver's first)
[warden] the image has trust settings of its own: in this build the relay's certificate takes their place
27.2.1
Wed Dec 30 08:50:17 PST 2026
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  /usr/local/bin/warden-io
exec "$AGENT" initialize --gateway="$GW"
unsetting: SSL_CERT_FILE HEX_CACERTS_PATH CURL_CA_BUNDLE REQUESTS_CA_BUNDLE MAVEN_OPTS PIP_CERT CARGO_HTTP_CAINFO NIX_SSL_CERT_FILE GRADLE_OPTS NODE_EXTRA_CA_CERTS
variables left that name a certificate file: 0
nscurl: the page: <title>Example Domain
go: added golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c
go: added rsc.io/quote v1.5.2
go: added rsc.io/sampler v1.3.0
go get exit 0
...certificate verification successful.
verify-cert exit 0
in the System keychain: SHA-256 hash: 4C639CFBF942D02B170DEF88E28D91A1395A6EEFF85A638FC95709629991F5CE
SHA256 Fingerprint=4C:63:9C:FB:F9:42:D0:2B:17:0D:EF:88:E2:8D:91:A1:39:5A:6E:EF:F8:5A:63:8F:C9:57:09:62:99:91:F5:CE
-rw-r--r--  1 root  wheel  323975 Dec 30 08:50 /etc/ssl/cert.pem
script ends, fail=0
warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-macos-vz/eic2/out/c2)
✅ UNCLOSED GET https://ocsp2.apple.com/ocsp03-devid08/MEcwRTBDMEEwPzAHBgUrDgMCGgQUM4HR79tosIUhTS7vr4xKaWQ8KmwEFFcX7aLP3HyYoRDg%2FL6HLSzy4xdUAggLSpq2
  SIGNATURES: ✅ All 197 signatures valid
  COMPLETENESS: ❌ 1 unclosed channels
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
######## this item's agent, with the new boot script (a clone)
clone c3: attach exit 0; under the mount root: 12 entries
cea0de8a47d2
detach exit 0; under the mount root now: 0 entries
$ warden build --driver vz --image <clone>/disk.img --script t.sh  : exit 0 in 45s
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: --driver; guest: the driver's first)
[warden] the image has trust settings of its own: in this build the relay's certificate takes their place
27.2.1
Wed Dec 30 08:51:06 PST 2026
cea0de8a47d23449cb6757bc7545111ca4a1a9ae5d3abdfdef45ca5bfb34a358  /usr/local/bin/warden-io
exec "$AGENT" initialize --gateway="$GW"
unsetting: SSL_CERT_FILE HEX_CACERTS_PATH CURL_CA_BUNDLE REQUESTS_CA_BUNDLE MAVEN_OPTS PIP_CERT CARGO_HTTP_CAINFO NIX_SSL_CERT_FILE GRADLE_OPTS NODE_EXTRA_CA_CERTS
variables left that name a certificate file: 0
nscurl: the page: <title>Example Domain
go: added golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c
go: added rsc.io/quote v1.5.2
go: added rsc.io/sampler v1.3.0
go get exit 0
...certificate verification successful.
verify-cert exit 0
in the System keychain: SHA-256 hash: CB21D1A4679BC37D398B050CF5D2AF73807AC1FEDF221AFA1F6A9FDCA08972C5
SHA256 Fingerprint=CB:21:D1:A4:67:9B:C3:7D:39:8B:05:0C:F5:D2:AF:73:80:7A:C1:FE:DF:22:1A:FA:1F:6A:9F:DC:A0:89:72:C5
-rw-r--r--  1 root  wheel  323975 Dec 30 08:51 /etc/ssl/cert.pem
script ends, fail=0
warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-macos-vz/eic2/out/c3)
✅ UNCLOSED POST https://gsp57-ssl-background.ls.apple.com/dispatcher.arpc (0 bytes)
✅ UNCLOSED GET https://ocsp2.apple.com/ocsp03-devid08/MEcwRTBDMEEwPzAHBgUrDgMCGgQUM4HR79tosIUhTS7vr4xKaWQ8KmwEFFcX7aLP3HyYoRDg%2FL6HLSzy4xdUAggLSpq2
  SIGNATURES: ✅ All 195 signatures valid
  COMPLETENESS: ❌ 2 unclosed channels
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
######## trust made to fail (a): the trust file's directory renamed in the clone
clone fa: attach exit 0; under the mount root: 12 entries
cea0de8a47d2
renamed: exit 0
detach exit 0; under the mount root now: 0 entries
$ warden build --driver vz --image <clone>/disk.img --script short.sh  : exit 1 in 30s
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: --driver; guest: the driver's first)
[warden] driver vz: making the relay's certificate trusted in the macOS guest: writing /private/var/protected/trustd/private/Admin.plist on the build's disk: openat private/var/protected/trustd/private/Admin.plist: no such file or directory
warden: build FAILED
[warden] ERROR: making the relay's certificate trusted in the macOS guest: writing /private/var/protected/trustd/private/Admin.plist on the build's disk: openat private/var/protected/trustd/private/Admin.plist: no such file or directory
  To fix: run the build again. If it fails the same way with an image of a newer macOS, that macOS may keep its trust settings elsewhere: build from the image before it (warden image list), and report it
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
######## trust made to fail (b): this item's agent, the driver of 47b7377
$ warden build --driver vz --image <clone>/disk.img --script short.sh  : exit 1 in 11s
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: --driver; guest: the driver's first)
warden-io: setup: CA install: macOS does not trust the relay's certificate, which this guest's driver makes trusted before the guest starts: security verify-cert: exit status 1: Cert Verify Result: CSSMERR_TP_NOT_TRUSTED
warden: build FAILED (exit code 1)
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
Wed Dec 30 16:51:58 UTC 2026
```

`part2`:

```
Wed Dec 30 16:52:21 UTC 2026
VM processes before, not of these builds: 46894 
######## interrupted (1): kill -INT warden while mnt is there
seen: mnt after 19 looks
warden ended with 130; its last lines:

Interrupted, cleaning up... (press ctrl+c again to force)
[warden] the image has trust settings of its own: in this build the relay's certificate takes their place
warden: build interrupted
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
######## interrupted (2): kill -9 the driver while mnt is there
seen: mnt after 18 looks
killed driver 13768
warden ended with 1; its last lines:
[warden] ERROR: driver defect: the driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz) ended with neither stopped nor failed

  This is a bug in the driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz) version dev; report it at https://github.com/buildwarden/buildwarden-driver-vz/issues/new

left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (85781 MB, ~/Library/Caches/warden); --cache removes it
Nothing to clean.
clean exit 0
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
######## interrupted (3): kill -9 the driver's process group while mnt is there
seen: mnt after 18 looks
driver 13909, its group 13909, warden 13893, this script's group 13500
13909 13909 ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist
13980 13909 hdiutil attach -nobrowse -mountroot $TMPDIR/warden-vz-1mfe6idx-9889
13985 13909 /System/Library/PrivateFrameworks/DiskImages.framework/Resources/diskimages-helper -uuid 5CAC54D5-7BAC-49D9-
13986 13909 /System/Library/PrivateFrameworks/DiskImages.framework/Resources/diskimages-helper -uuid 5CAC54D5-7BAC-49D9-
warden ended with 1; its last lines:
[warden] ERROR: driver defect: the driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz) ended with neither stopped nor failed

  This is a bug in the driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz) version dev; report it at https://github.com/buildwarden/buildwarden-driver-vz/issues/new

left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (85781 MB, ~/Library/Caches/warden); --cache removes it
Nothing to clean.
clean exit 0
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
######## ends (1): kill -9 warden mid-build
part2.sh: child setpgid (14228 to 14228): Operation not permitted
driver gone after about 1 s
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
######## ends (2): kill -9 the driver alone mid-build
warden ended with 1; its last lines:
    [warden] the image has trust settings of its own: in this build the relay's certificate takes their place

  This is a bug in the driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz) version dev; report it at https://github.com/buildwarden/buildwarden-driver-vz/issues/new

left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
######## ends (3): the driver stopped, warden killed, then clean
left: disks of builds 0, work directories 1, run processes 0, VM processes 1, mounts 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Cleaning up after build d2avymcg (vz)
Removing $TMPDIR/warden-vz-d2avymcg-1261215737
Cleaning up after build x9feim6y (vz)
Kept the cache (85781 MB, ~/Library/Caches/warden); --cache removes it
Removed 3 resource(s).
clean exit 0
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (85781 MB, ~/Library/Caches/warden); --cache removes it
Nothing to clean.
clean exit 0
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
######## two builds one after the other, --no-compress, the same --output
$ warden build --driver vz --script t.sh --no-compress : exit 0 in 21s
[warden] driver: vz for vm:darwin/arm64 (driver: --driver; guest: the driver's first)
[warden] the image has trust settings of its own: in this build the relay's certificate takes their place
27.2.1
Wed Dec 30 08:53:29 PST 2026
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  /usr/local/bin/warden-io
exec "$AGENT" initialize --gateway="$GW" --ip="$SELF"
unsetting: SSL_CERT_FILE HEX_CACERTS_PATH CURL_CA_BUNDLE REQUESTS_CA_BUNDLE MAVEN_OPTS PIP_CERT CARGO_HTTP_CAINFO NIX_SSL_CERT_FILE GRADLE_OPTS NODE_EXTRA_CA_CERTS
variables left that name a certificate file: 0
nscurl: the page: <title>Example Domain
go: added golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c
go: added rsc.io/quote v1.5.2
go: added rsc.io/sampler v1.3.0
go get exit 0
...certificate verification successful.
verify-cert exit 0
in the System keychain: SHA-256 hash: 91D359FDB2F727ABE19A92B1AAA9E4C4B9E44014BE4B3C61C6600394ED29CB65
SHA256 Fingerprint=91:D3:59:FD:B2:F7:27:AB:E1:9A:92:B1:AA:A9:E4:C4:B9:E4:40:14:BE:4B:3C:61:C6:60:03:94:ED:29:CB:65
-rw-r--r--  1 root  wheel  323975 Dec 30 08:53 /etc/ssl/cert.pem
script ends, fail=0
warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-macos-vz/eic2/out/seq)
4bcd246b0cb426faa918661a7bff68eec66f979838efaaf341eff61ac7e0864d  out/seq/ca.cert.pem
second: exit 0
nscurl: the page: <title>Example Domain
go get exit 0
verify-cert exit 0
in the System keychain: SHA-256 hash: 3DF50CD3275A6B527AAF45286B05C81FAFD32FDB3774D7F6EEA693B2BFFD8EAE
SHA256 Fingerprint=3D:F5:0C:D3:27:5A:6B:52:7A:AF:45:28:6B:05:C8:1F:AF:D3:2F:DB:37:74:D7:F6:EE:A6:93:B2:BF:FD:8E:AE
warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-macos-vz/eic2/out/seq)
cd3edf80d339dd0872a61155af0abe39ebf415190a90c0fe0a2a6e0e82cb72fc  out/seq/ca.cert.pem
build-output.log
ca.cert.pem
driver.json
environment.json
ledger
relay.log
upstream-roots.pem
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
######## two builds started together
hdiutil: info: cannot find IO media
part2.sh: child setpgid (16059 to 16059): Operation not permitted
part2.sh: child setpgid (16101 to 16101): Operation not permitted
$ warden build --driver vz --script t.sh  : exit 0 in 22s
nscurl: the page: <title>Example Domain
go get exit 0
verify-cert exit 0
SHA256 Fingerprint=25:C8:4E:A9:C9:44:66:67:34:3C:43:E3:DD:A4:01:AE:C4:C6:87:5F:92:52:36:A4:48:21:98:66:3C:5A:58:A1
warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-macos-vz/eic2/out/p1)
✅ UNCLOSED POST https://gsp57-ssl-background.ls.apple.com/dispatcher.arpc (0 bytes)
  SIGNATURES: ✅ All 205 signatures valid
  COMPLETENESS: ❌ 1 unclosed channels
$ warden build --driver vz --script t.sh  : exit 0 in 24s
nscurl: the page: <title>Example Domain
go get exit 0
verify-cert exit 0
SHA256 Fingerprint=C1:EE:57:D5:80:50:B0:28:43:DD:D8:12:9A:27:CC:59:D6:CF:DD:D3:5F:76:81:44:29:ED:83:81:AC:14:47:0D
warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-macos-vz/eic2/out/p2)
✅ UNCLOSED POST https://gsp57-ssl-background.ls.apple.com/dispatcher.arpc (0 bytes)
✅ UNCLOSED GET https://ocsp2.apple.com/ocsp03-devid08/MEcwRTBDMEEwPzAHBgUrDgMCGgQUM4HR79tosIUhTS7vr4xKaWQ8KmwEFFcX7aLP3HyYoRDg%2FL6HLSzy4xdUAggLSpq2
  SIGNATURES: ✅ All 195 signatures valid
  COMPLETENESS: ❌ 2 unclosed channels
most build disks attached at one time: 2
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
VM processes after: 46894 
Wed Dec 30 16:54:23 UTC 2026
```

`part3`:

```
Wed Dec 30 16:54:50 UTC 2026
VM processes before, not of these builds: 46894 
######## ends (3) again, looking closer
part3.sh: child setpgid (17208 to 17208): Operation not permitted
-- while it runs
17000 16989 S    ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden --color never build --driver vz --script ~/buil
17010 17000 S    ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz run
17014     1 Ss   /System/Library/Frameworks/Virtualization.framework/Versions/A/XPCServices/com.apple.Virtualization.VirtualMachine.xpc/Contents/MacOS/com.apple.Virtualization.VirtualMachine
17168     1 Rs   /System/Library/Frameworks/Virtualization.framework/Versions/A/XPCServices/com.apple.Virtualization.VirtualMachine.xpc/Contents/MacOS/com.apple.Virtualization.VirtualMachine
46894     1 Ss   /System/Library/Frameworks/Virtualization.framework/Versions/A/XPCServices/com.apple.Virtualization.VirtualMachine.xpc/Contents/MacOS/com.apple.Virtualization.VirtualMachine
warden 17000, its children: 17010
-- driver stopped, warden killed
46894     1 Ss   /System/Library/Frameworks/Virtualization.framework/Versions/A/XPCServices/com.apple.Virtualization.VirtualMachine.xpc/Contents/MacOS/com.apple.Virtualization.VirtualMachine
left: disks of builds 0, work directories 1, run processes 0, VM processes 1, mounts 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Cleaning up after build 3rqzdhng (vz)
Removing $TMPDIR/warden-vz-3rqzdhng-1716020252
Kept the cache (85781 MB, ~/Library/Caches/warden); --cache removes it
Removed 2 resource(s).
clean exit 0
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
46894     1 Ss   /System/Library/Frameworks/Virtualization.framework/Versions/A/XPCServices/com.apple.Virtualization.VirtualMachine.xpc/Contents/MacOS/com.apple.Virtualization.VirtualMachine
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (85781 MB, ~/Library/Caches/warden); --cache removes it
Nothing to clean.
clean exit 0
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
######## interrupted (4): the driver killed while the clone is mounted
seen: the clone's Data volume mounted
killed 17389
warden ended with 1; its last lines:
[warden] ERROR: driver defect: the driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz) ended with neither stopped nor failed

  This is a bug in the driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz) version dev; report it at https://github.com/buildwarden/buildwarden-driver-vz/issues/new

left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (85781 MB, ~/Library/Caches/warden); --cache removes it
Nothing to clean.
clean exit 0
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
######## interrupted (5): warden and the driver's group killed while the clone is mounted
seen: the clone's Data volume mounted
killed warden 18379 and group 18428
left: disks of builds 1, work directories 1, run processes 0, VM processes 1, mounts 2
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Cleaning up after build supqv3g7 (vz)
Detaching the disk images in $TMPDIR/warden-vz-supqv3g7-2823007825
Removing $TMPDIR/warden-vz-supqv3g7-2823007825
Kept the cache (85781 MB, ~/Library/Caches/warden); --cache removes it
Removed 2 resource(s).
clean exit 0
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
######## interrupted (6): warden interrupted while the clone is mounted
seen: the clone's Data volume mounted
warden ended with 130; its last lines:

Interrupted, cleaning up... (press ctrl+c again to force)
[warden] the image has trust settings of its own: in this build the relay's certificate takes their place
warden: build interrupted
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
```

`part4`:

```
######## AGENTS.md case 13, without its build
the driver holds the guest file whole: exit 0
vz prepared macOS image (warden-boot): link-channel stamp current
relay resolvers: 8.8.8.8, 8.8.4.4, 1.1.1.1 (from /etc/resolv.conf)
ok
[warden] driver vz: preparing a macOS base image needs root (it installs root-owned system files into the image)
[warden] ERROR: preparing a macOS base image needs root (it installs root-owned system files into the image)
  To fix: sudo warden image prepare --driver vz
warden-driver-vz
-- plain go build, unsigned
[warden] driver vz: this warden-driver-vz was built without its guest files
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
[warden] driver vz: this warden-driver-vz was built without its guest files
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
-- plain go build, signed
[warden] driver vz: this warden-driver-vz was built without its guest files
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
[warden] driver vz: this warden-driver-vz was built without its guest files
[warden] ERROR: this warden-driver-vz was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-vz, which embeds them
```

`part5`:

```
######## f16: the older image kept
$ warden build --driver vz --image <clone>/disk.img --script t.sh  : exit 0 in 22s
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: --driver; guest: the driver's first)
[warden] the image has trust settings of its own: in this build the relay's certificate takes their place
27.2
Wed Dec 30 09:00:58 PST 2026
301152b0faed7225e6717d6ea1e66d1f98e958eab5f2cb5dcd4c7d22d602fefc  /usr/local/bin/warden-io
exec "$AGENT" initialize --gateway="$GW" --ip="$SELF"
unsetting: SSL_CERT_FILE HEX_CACERTS_PATH CURL_CA_BUNDLE REQUESTS_CA_BUNDLE MAVEN_OPTS PIP_CERT CARGO_HTTP_CAINFO NIX_SSL_CERT_FILE GRADLE_OPTS NODE_EXTRA_CA_CERTS
variables left that name a certificate file: 0
nscurl: the page: <title>Example Domain
go: added golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c
go: added rsc.io/quote v1.5.2
go: added rsc.io/sampler v1.3.0
go get exit 0
...certificate verification successful.
verify-cert exit 0
in the System keychain: SHA-256 hash: 87C3A4F3FEE44E9009B9F53DC06C0C48116FDFBD80F9A931D3B7C8CCBE434C7C
SHA256 Fingerprint=87:C3:A4:F3:FE:E4:4E:90:09:B9:F5:3D:C0:6C:0C:48:11:6F:DF:BD:80:F9:A9:31:D3:B7:C8:CC:BE:43:4C:7C
-rw-r--r--  1 root  wheel  334676 Dec 30 09:00 /etc/ssl/cert.pem
script ends, fail=0
warden: build SUCCEEDED (output: ~/buildwarden-loop/.scratch/c-macos-vz/eic2/out/older)
✅ UNCLOSED POST https://gsp57-ssl-background.ls.apple.com/dispatcher.arpc (0 bytes)
✅ UNCLOSED GET https://ocsp2.apple.com/ocsp03-devid08/MEcwRTBDMEEwPzAHBgUrDgMCGgQUM4HR79tosIUhTS7vr4xKaWQ8KmwEFFcX7aLP3HyYoRDg%2FL6HLSzy4xdUAggLSpq2
  SIGNATURES: ✅ All 203 signatures valid
  COMPLETENESS: ❌ 2 unclosed channels
left: disks of builds 0, work directories 0, run processes 0, VM processes 1, mounts 0
```

`rest/partA`:

```
Wed Dec 30 17:01:52 UTC 2026
## 8 and 2
ls: ~/Library/Caches/warden/relay: No such file or directory
== dl1: exit 0 in 16s; VMs seen 2
== dl2: exit 0 in 14s; VMs seen 2
   dl1 Downloading lines: 1; 1 ok
   inspect exit 0:  SIGNATURES: ✅ All 13 signatures valid; COMPLETENESS: ❌ 1 unclosed channels;
   relay.log: relay 1.0.0-dev.1 started: mode vm; claim_token values: 0; placeholders 0
   dl2 Downloading lines: 0; 1 ok
   inspect exit 0:  SIGNATURES: ✅ All 13 signatures valid; COMPLETENESS: ❌ 1 unclosed channels;
   relay.log: relay 1.0.0-dev.1 started: mode vm; claim_token values: 0; placeholders 0
[warden] Downloading relay 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/
{
  "name": "vz",
  "version": "dev",
  "contract": 1,
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz",
  "sha256": "5a6781dfb0e720705763eb1effbfb6930fac1a4c1a8c874f41d97d398dae0a0d",
  "found": "beside-warden",
  "shadowed": []
}
5a6781dfb0e720705763eb1effbfb6930fac1a4c1a8c874f41d97d398dae0a0d  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    disk     disk.img  64.0 GB  sha256:b99439fb7d8d  prepared by warden dev from 1 input(s)
✅ ENVIRONMENT  (2264 bytes)
✅ GET /bootstrap (39 bytes)
✅ GET /build-script (200 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml (4191 bytes)
== manifest: exit 0 in 13s; VMs seen 2
   inspect exit 0:  SIGNATURES: ✅ All 13 signatures valid; COMPLETENESS: ❌ 1 unclosed channels;
== wrong: exit 1 in 0s; VMs seen 0
== empty1: exit 1 in 1s; VMs seen 1
   panic lines 1; lines after end Kernel panic 0
== reset1: exit 1 in 1s; VMs seen 1
   Run /init lines 2
== empty2: exit 1 in 1s; VMs seen 1
   panic lines 1; lines after end Kernel panic 0
== reset2: exit 1 in 0s; VMs seen 1
   Run /init lines 2
== empty3: exit 1 in 1s; VMs seen 1
   panic lines 1; lines after end Kernel panic 0
== reset3: exit 1 in 1s; VMs seen 1
   Run /init lines 2
## 12
== klog: exit 1 in 0s; VMs seen 0
<5>[    0.000000] Kernel command line: console=hvc0 panic=0 warden.claim_token=<claim token>
<6>[    0.015069] smp: Brought up 1 node, 4 CPUs
<6>[    0.015914] Memory: 466512K/524288K available (14144K kernel code, 2098K rwdata, 9188K rodata, 2176K init, 9268K bss, 53840K reserved, 0K cma-reserved)
   relay.log: ; claim_token values: 0; placeholders 1
== klog2: exit 1 in 0s; VMs seen 0
<5>[    0.000000] Kernel command line: console=hvc0 panic=0 warden.claim_token=<claim token>
<6>[    0.014133] smp: Brought up 1 node, 2 CPUs
<6>[    0.015014] Memory: 981308K/1048576K available (14144K kernel code, 2098K rwdata, 9188K rodata, 2176K init, 9268K bss, 63544K reserved, 0K cma-reserved)
   relay.log: ; claim_token values: 0; placeholders 1
== size2: exit 0 in 13s; VMs seen 2
   inspect exit 0:  SIGNATURES: ✅ All 11 signatures valid; COMPLETENESS: ✅ All channels closed;
== mem256: exit 1 in 1s; VMs seen 0
== cpu999: exit 1 in 0s; VMs seen 0
== cpu0: exit 1 in 0s; VMs seen 0
--- wrong
[warden] ERROR: the relay's manifest from ~/buildwarden-loop/.scratch/c-macos-vz/eic2/rest/rel has SHA-256 39adc3f004258d15396480cef654b02d002b71aab1c5333012672639f45100ed, not the 0000000000000000000000000000000000000000000000000000000000000000 that relay_verify = sha256:0000000000000000000000000000000000000000000000000000000000000000 in ~/buildwarden-loop/.scratch/c-macos-vz/eic2/rest/cfg/wrong.toml expects
  To fix: check the source, or change the digest relay_verify names
--- empty1
[warden] ERROR: driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz): the relay VM stopped before its relay started (its kernel panicked): [    0.041858] md: Skipping autodetection of RAID arrays. (raid=autodetect will force) / [    0.041881] List of all partitions: / [    0.041891] No filesystem could mount root, tried: / [    0.041891] / [
  The driver's last output:
    [warden] driver vz: the relay VM stopped before its relay started (its kernel panicked): [    0.041858] md: Skipping autodetection of RAID arrays. (raid=autodetect will force) / [    0.041881] List of all partitions: / [    0.041891] No filesystem could mount root, tried: / [    0.041891] / [    0.041920] Kernel panic - not syncing: VFS: Unable to mount root fs on "" or unknown-block(0,0); its console is in ~/bui

--- reset1
[warden] ERROR: driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz): the relay VM stopped before its relay started (it was reset and booted again): [    0.044591] Key type fscrypt-provisioning registered / [    0.044757] clk: Disabling unused clocks / [    0.044774] PM: genpd: Disabling unused power domains / [    0.044886] Freeing unused k
  The driver's last output:
    [warden] driver vz: the relay VM stopped before its relay started (it was reset and booted again): [    0.044591] Key type fscrypt-provisioning registered / [    0.044757] clk: Disabling unused clocks / [    0.044774] PM: genpd: Disabling unused power domains / [    0.044886] Freeing unused kernel memory: 2176K / [    0.044926] Run /init as init process; its console is in ~/buildwarden-loop/.scratch/c-macos-vz/ei

--- klog
[warden] ERROR: driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz): the relay VM stopped before its relay started (it powered off): <7>[    0.044633]   with arguments: / <7>[    0.044633]     /init / <7>[    0.044634]   with environment: / <7>[    0.044634]     HOME=/ / <7>[    0.044634]     TERM=linux; its console is in ~/buildwarden-loop
  The driver's last output:
    [warden] driver vz: the relay VM stopped before its relay started (it powered off): <7>[    0.044633]   with arguments: / <7>[    0.044633]     /init / <7>[    0.044634]   with environment: / <7>[    0.044634]     HOME=/ / <7>[    0.044634]     TERM=linux; its console is in ~/buildwarden-loop/.scratch/c-macos-vz/eic2/rest/out/klog/relay.log

--- klog2
[warden] ERROR: driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz): the relay VM stopped before its relay started (it powered off): <7>[    0.042229]   with arguments: / <7>[    0.042230]     /init / <7>[    0.042230]   with environment: / <7>[    0.042230]     HOME=/ / <7>[    0.042231]     TERM=linux; its console is in ~/buildwarden-loop
  The driver's last output:
    [warden] driver vz: the relay VM stopped before its relay started (it powered off): <7>[    0.042229]   with arguments: / <7>[    0.042230]     /init / <7>[    0.042230]   with environment: / <7>[    0.042230]     HOME=/ / <7>[    0.042231]     TERM=linux; its console is in ~/buildwarden-loop/.scratch/c-macos-vz/eic2/rest/out/klog2/relay.log

--- mem256
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-vz/eic2/rest/cfg/mem256.toml [driver.vz] relay_memory_mb: 256 MiB is below the floor of 512 MiB, which the relay release 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/ states for linux-vm/v1
  To fix: set it to 512 or more, or remove it to use 512
--- cpu999
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-vz/eic2/rest/cfg/cpu999.toml [driver.vz] relay_cpus: 999 is more than the 64 CPUs that Virtualization.framework allows on this Mac
  To fix: set it to 64 or less
--- cpu0
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-vz/eic2/rest/cfg/cpu0.toml [driver.vz] relay_cpus: 0 is below the floor of 1, the fewest CPUs a relay VM runs with
  To fix: set it to 1 or more, or remove it for the default
## 6
item doctor 0
item list 0
item verify 0
== item-build: exit 0 in 14s; VMs seen 2
pin doctor 0
pin list 0
pin verify 0
== pin-build: exit 0 in 11s; VMs seen 1
--- diff doctor
--- diff list
--- diff verify
--- diff build
3d2
< [warden] the image has trust settings of its own: in this build the relay's certificate takes their place
7c6
< warden: build SUCCEEDED (output: out/item-build)
---
> warden: build SUCCEEDED (output: out/pin-build)
--- item relay.log
2026-12-30T17:04:55.845Z INFO relay 1.0.0-dev.1 started: mode vm, claim address <LAN address>:8301, build interface eth0
2026-12-30T17:04:55.898Z INFO resolvers from the claim: 8.8.8.8, 8.8.4.4, 1.1.1.1
2026-12-30T17:04:55.899Z INFO relay address 100.127.255.253, build link 100.127.255.252/30
--- pin relay.log
2026/12/30 09:07:09 relay: awaiting claim on 127.0.0.1:56856
2026/12/30 09:07:09 relay: host mode, fd 3, link 100.127.255.252/30, relay 100.127.255.253, guest 100.127.255.254
2026/12/30 09:07:09 relay: upstream resolvers: 8.8.8.8, 8.8.4.4, 1.1.1.1 (claim)
2026/12/30 09:07:09 relay: loaded 1 upstream CA bundle(s)
2026/12/30 09:07:09 relay: environment recorded (2264 bytes)
2026/12/30 09:07:09 relay: listening on :53/udp :80/tcp :443/tcp :8300/tcp
## 4
== kill9warden: warden 30830 driver 30839
   before: driver run 1; VMs 2; work dirs warden-vz-z4txgoov-119637219 
   warden exit 137
   +4 s: driver run 0; VMs 0; work dirs 
== kill9driver: warden 31057 driver 31066
   before: driver run 1; VMs 2; work dirs warden-vz-6h0m7r84-2566182072 
   warden exit 1
   +4 s: driver run 0; VMs 0; work dirs 
Removing $TMPDIR/warden-vz-6h0m7r84-2566182072
warden: build FAILED
[warden] ERROR: driver defect: the driver "vz" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz) ended with neither stopped nor failed
== stop: warden 31298 driver 31307
   before: driver run 1; VMs 2; work dirs warden-vz-aq46hqiu-2876684425 
   driver group 31307, holder in 31307
   warden exit 137
   +4 s: driver run 1; VMs 2; work dirs warden-vz-aq46hqiu-2876684425 
   driver stat TN  
   clean 1 exit 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Cleaning up after build aq46hqiu (vz)
Removing the build's driver, process 31307 (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz)
Removing $TMPDIR/warden-vz-aq46hqiu-2876684425
Cleaning up after build z4txgoov (vz)
Kept the cache (85773 MB, ~/Library/Caches/warden); --cache removes it
Removed 4 resource(s).
   clean 2 exit 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (85773 MB, ~/Library/Caches/warden); --cache removes it
Nothing to clean.
   after clean: driver run 0; VMs 0; work dirs 
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (85773 MB, ~/Library/Caches/warden); --cache removes it
Nothing to clean.
   end: driver run 0; VMs 0; work dirs 
Wed Dec 30 17:08:12 UTC 2026
```

`rest/lone`:

```
## 13, the lone driver's build
go on PATH: none
== lone: exit 0 in 13s; VMs seen 2
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  /usr/local/bin/warden-io
one-file build ok
warden: build SUCCEEDED (output: out/lone)
  "path": "~/buildwarden-loop/.scratch/c-macos-vz/eic2/one/d/warden-driver-vz",
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
   end: driver run 0; VMs 0; work dirs 
```

`rest/case11`:

```
32296 /bin/zsh
== launchd: exit 0 in 14s; VMs seen 2
   end: driver run 0; VMs 0; work dirs 
```

`rest/launchd`:

```
bootstrap 0
bootout 0
agents left: 0
```

`rest/partB`:

```
Wed Dec 30 17:08:40 UTC 2026
## 10
== lan-allow: exit 0 in 13s; VMs seen 2
lan status 200
curl exit 0
hello from the Mac's LAN address
   inspect exit 0:  SIGNATURES: ✅ All 11 signatures valid; COMPLETENESS: ✅ All channels closed;
✅ GET http://<LAN address>/hello.txt (33 bytes)
   server saw 1 requests: ::ffff:<LAN address> - - [30/Dec/2026 09:08:54] "GET /hello.txt HTTP/1.1" 200 -
== lan-none: exit 0 in 13s; VMs seen 2
lan status 502
curl exit 0
upstream unreachable
   server saw 0 more requests
2026-12-30T17:09:06.928Z WARN 502 for http://<LAN address>/hello.txt: <LAN address> resolves to <LAN address>, which is refused: a private or local address that upstream_allow does not list
Wed Dec 30 17:09:07 UTC 2026
## 9
== tput-item-1: exit 0 in 39s; VMs seen 2
   item 1 tput 23.40 s
== tput-pin-1: exit 0 in 45s; VMs seen 1
   pin 1 tput 33.72 s
== tput-item-2: exit 0 in 43s; VMs seen 2
   item 2 tput 29.52 s
== tput-pin-2: exit 0 in 45s; VMs seen 1
   pin 2 tput 33.31 s
== tput-item-3: exit 0 in 43s; VMs seen 2
   item 3 tput 28.48 s
== tput-pin-3: exit 0 in 44s; VMs seen 1
   pin 3 tput 33.31 s
== tput-item-4: exit 0 in 41s; VMs seen 2
   item 4 tput 26.26 s
== tput-pin-4: exit 124 in 900s; VMs seen 1
   pin 4 
== tput-item-5: exit 0 in 44s; VMs seen 2
   item 5 tput 29.48 s
== tput-pin-5: exit 124 in 900s; VMs seen 1
   pin 5 
Wed Dec 30 17:44:52 UTC 2026
## 7
== build-link: exit 0 in 129s; VMs seen 4
3 build 2 sees nothing of build 1, kept (--keep-vms) : pass
# build 1 kept 1 work directory(ies); removed with ~/buildwarden-loop/.scratch/c-macos-vz/eic2/rest/bl/kept
4 each part DRV-79 rests on, broken : not applicable: by construction (DRV-80)
build-link: evidence in ~/buildwarden-loop/.scratch/c-macos-vz/eic2/rest/bl
   end: driver run 0; VMs 0; work dirs 
Wed Dec 30 17:47:01 UTC 2026
```

`rest/more`:

```
== tput-pin-6: exit 0 in 47s; VMs seen 1
   pin 6 tput 36.05 s
== tput-pin-7: exit 0 in 43s; VMs seen 1
   pin 7 tput 31.02 s
   end: driver run 0; VMs 0; work dirs 
```

`rest/net`:

```
### net before 17:01:52Z
lo0 inet: 13
real	0m0.054s
HTTP/2 200 
utun: 8 bridge: 1
### net after 17:47:01Z
lo0 inet: 13
real	0m0.005s
HTTP/2 200 
utun: 8 bridge: 1
```

The suite:

```
go run ./conformance/driver/cmd/driver-conformance --driver ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz \
		
run: qualification; guests darwin
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
skip static: images by name (DRV-87): the driver lists no images
ok   static: relay shapes (DRV-71)
ok   static: relay VM keys together (DRV-72)
ok   static: undeclared argument (DRV-C2, DRV-30, DRV-68)
ok   static: only the named file (DRV-C3)
ok   static: tables it does not own (DRV-C4, DRV-C5)
ok   static: config file and key refused (DRV-C6, DRV-C7, DRV-68)
ok   static: relay keys refused (DRV-C13, DRV-C14, DRV-C15, DRV-C16, DRV-C7)
ok   static: a listed key in another letter case (DRV-C12, DRV-C7)
ok   static: reap with its config file gone (DRV-C10)
ok   static: probes (DRV-30, DRV-31)
ok   static: guests (DRV-84, DRV-30, DRV-31)
skip static: probes of a build's image (DRV-89, DRV-30, DRV-31): the driver lists no images
skip static: an image to come (DRV-91): the driver lists no images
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
ok   lifecycle[darwin]: inputs (DRV-45)
ok   lifecycle[darwin]: failure (DRV-45)
ok   lifecycle[darwin]: stop (DRV-24, DRV-49)
ok   lifecycle[darwin]: end of input (DRV-50, DRV-51)
ok   lifecycle[darwin]: orphaned (DRV-51)
ok   lifecycle[darwin]: kill (DRV-24, DRV-61, DRV-C10)
ok   lifecycle[darwin]: reap (DRV-24)
ok   lifecycle[darwin]: diagnostics (DRV-45, DRV-92)
ok   lifecycle[darwin]: two at once (DRV-45)
skip lifecycle[darwin]: clean (DRV-27, DRV-55, DRV-58): clean is not listed
ok   lifecycle[darwin]: keep (DRV-24, DRV-49)
skip lifecycle[darwin]: shell (DRV-28, DRV-53, DRV-65, DRV-66): capabilities.shell is false
skip lifecycle[darwin]: exited (DRV-48): capabilities.exited is false
ok   lifecycle[darwin]: doctor (DRV-25)
guest darwin: pass
```
