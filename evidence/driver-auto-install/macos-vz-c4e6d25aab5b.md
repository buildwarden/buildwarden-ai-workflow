# driver-auto-install: validate/macos-vz at buildwarden c4e6d25aab5b

Session `macbook.attended-20261228T231044Z`, 2026-12-28 23:10 to 23:14Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple
M5 Max, macOS 27.2.1, darwin/arm64. Worktree detached and clean at the pushed head `c4e6d25aab5b6980dc1d701bf40aa3426b0a4616` (PR 223),
which had not moved at the end. No sudo and no setting changed.
Builds were run straight from the session's shell, which has macOS's Local Network permission. The guest image is
`macos-0181f7e0b146845c`, prepared before. The drivers' folder was one of the round.

## Result: **pass**

Cases 1 to 8 of the item's note, "Native cases", against the live registry, `https://buildwarden.github.io/buildwarden-registry`, and
the published driver vz 1.0.0-dev.1.

| Case | Seen |
|---|---|
| 1 first build | `driver which` says `fits (would download 1.0.0-dev.1 from ...)`, `doctor` exits 1 with the install line, `clean` exits 0, and the folder is empty after each. The build prints the four lines, downloads, and passes; the file's SHA-256 is the entry's; `driver.json` has `installed_from` |
| 2 no registry in reach, installed | passes; no `registry:` line, no `installed_from` |
| 3 `install = "never"` | exit 1 with `warden driver install vz`, the folder empty; that command installs it and the build then passes |
| 4 no registry in reach, not installed | exit 1 with the registry's address and the fix; the folder is empty |
| 5 one digit changed | exit 1 with both digests; the folder holds only its lock file |
| 6 two at once | one `downloading` line between them, both pass; the other waits and says so |
| 7 the driver | vz, which ran a VM; the downloaded file's strict signature check passes, with the virtualization entitlement |
| 8 old copies | `dist/old/warden-driver-vz` is there, `dist/warden-driver-vz` is not; `driver which --driver vz` exits 1, not installed |

Every passing build has all 11 signatures valid. No driver process or work directory was left.

The output, whole. `<round>` is the round's directory, and `$D` the drivers' folder; nothing else is changed:

```
Mon Dec 28 23:13:00 UTC 2026
PATH holds drivers: 0
{
  "registry_version": 1,
  "name": "vz",
  "entries": [
    {
      "name": "vz",
      "version": "1.0.0-dev.1",
      "spec_version": [
        1
      ],
      "host": "darwin/arm64",
      "guests": [
        "vm:darwin/arm64"
      ],
      "location": "https://github.com/buildwarden/buildwarden-driver-vz/releases/download/v1.0.0-dev.1/warden-driver-vz-darwin-arm64#sha256:ba300fa80eaa2dd504fb17f7c3c600a62277db2b04167d1f4f328ea0e7ed4d35"
    }
  ]
}

the entry's digest: ba300fa80eaa2dd504fb17f7c3c600a62277db2b04167d1f4f328ea0e7ed4d35

######## case 1
$D:

$ <round>/A/warden --color never driver which   (in w)
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: vz for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)
  vz           fits (would download 1.0.0-dev.1 from https://buildwarden.github.io/buildwarden-registry)
  hyperv       not considered
  firecracker  not considered
  qemu         not considered
  finch        not considered
  podman       not considered
  docker       not considered
exit 0
$D:

$ <round>/A/warden --color never doctor   (in w)
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: doctor checks an installed driver, and vz is not installed: a build here would download vz 1.0.0-dev.1
  To fix: `warden driver install vz`, then `warden doctor`
exit 1
$D:

$ <round>/A/warden --color never clean   (in w)
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] no installed driver fits vm:darwin/arm64 (this machine's own), so there are no builds to clean up after; name a driver to clean up after its builds
Kept the cache (85773 MB, ~/Library/Caches/warden); --cache removes it
Nothing to clean.
exit 0
$D:

$ <round>/A/warden --color never build --script <round>/build.sh -o <round>/out/b1   (in w)
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)
[warden] vz is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] registry: https://buildwarden.github.io/buildwarden-registry
[warden] downloading vz 1.0.0-dev.1 for darwin/arm64 from https://github.com/buildwarden/buildwarden-driver-vz/releases/download/v1.0.0-dev.1/warden-driver-vz-darwin-arm64
[warden] installed vz 1.0.0-dev.1: <round>/D/warden-driver-vz
[warden] input: script <round>/build.sh (--script)
27.2.1
auto-install build ok
warden: build SUCCEEDED (output: <round>/out/b1)
exit 0
$D: .lock warden-driver-vz
total 35520
drwxr-xr-x@  4 jeff  staff       128 Dec 28 15:13 .
drwxr-xr-x@ 13 jeff  staff       416 Dec 28 15:13 ..
-rw-------@  1 jeff  staff         0 Dec 28 15:13 .lock
-rwxr-xr-x@  1 jeff  staff  18185824 Dec 28 15:13 warden-driver-vz
driver.json of b1:
{
  "name": "vz",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "<round>/D/warden-driver-vz",
  "sha256": "ba300fa80eaa2dd504fb17f7c3c600a62277db2b04167d1f4f328ea0e7ed4d35",
  "found": "installed",
  "shadowed": [],
  "installed_from": {
    "registry": "https://buildwarden.github.io/buildwarden-registry",
    "location": "https://github.com/buildwarden/buildwarden-driver-vz/releases/download/v1.0.0-dev.1/warden-driver-vz-darwin-arm64",
    "digest": "sha256:ba300fa80eaa2dd504fb17f7c3c600a62277db2b04167d1f4f328ea0e7ed4d35"
  }
}
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
installed file: ba300fa80eaa2dd504fb17f7c3c600a62277db2b04167d1f4f328ea0e7ed4d35  D/warden-driver-vz
the entry's digest: same

######## case 7: the signature and the entitlement of the downloaded file
codesign --verify --strict: exit 0
	[Key] com.apple.security.virtualization
	[Value]
		[Bool] true
com.apple.provenance: 

######## case 2: WARDEN_REGISTRIES=https://registry.invalid

$ <round>/A/warden --color never build --script <round>/build.sh -o <round>/out/b2   (in w)
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)
[warden] input: script <round>/build.sh (--script)
27.2.1
auto-install build ok
warden: build SUCCEEDED (output: <round>/out/b2)
exit 0
registry: lines: 0; installed_from in driver.json: 0
driver.json of b2:
{
  "name": "vz",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "<round>/D/warden-driver-vz",
  "sha256": "ba300fa80eaa2dd504fb17f7c3c600a62277db2b04167d1f4f328ea0e7ed4d35",
  "found": "installed",
  "shadowed": []
}
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed

######## case 3: install = "never" in warden.toml
$D emptied
$D:

$ <round>/A/warden --color never build --script <round>/build.sh -o <round>/out/b3a   (in w3)
[warden] config: <round>/w3/warden.toml (found in the working directory)
[warden] ERROR: no installed driver fits vm:darwin/arm64 (this machine's own), and [drivers] install is "never" in <round>/w3/warden.toml:
  vz: not installed
  hyperv: not installed
  firecracker: not installed
  qemu: not installed
  finch: not installed
  podman: not installed
  docker: not installed
  To fix: `warden driver install vz`, which runs vm:darwin/arm64
exit 1
$D:

$ <round>/A/warden --color never driver install vz   (in w3)
[warden] config: <round>/w3/warden.toml (found in the working directory)
[warden] registry: https://buildwarden.github.io/buildwarden-registry
[warden] downloading vz 1.0.0-dev.1 for darwin/arm64 from https://github.com/buildwarden/buildwarden-driver-vz/releases/download/v1.0.0-dev.1/warden-driver-vz-darwin-arm64
[warden] installed vz 1.0.0-dev.1: <round>/D/warden-driver-vz
exit 0
$D: .lock warden-driver-vz

$ <round>/A/warden --color never build --script <round>/build.sh -o <round>/out/b3b   (in w3)
[warden] config: <round>/w3/warden.toml (found in the working directory)
[warden] driver: vz for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)
[warden] input: script <round>/build.sh (--script)
27.2.1
auto-install build ok
warden: build SUCCEEDED (output: <round>/out/b3b)
exit 0
$D: .lock warden-driver-vz
driver.json of b3b:
{
  "name": "vz",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "<round>/D/warden-driver-vz",
  "sha256": "ba300fa80eaa2dd504fb17f7c3c600a62277db2b04167d1f4f328ea0e7ed4d35",
  "found": "installed",
  "shadowed": []
}
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed

######## case 4: not installed, WARDEN_REGISTRIES=https://registry.invalid
$D emptied
$D:

$ <round>/A/warden --color never build --script <round>/build.sh -o <round>/out/b4   (in w)
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: no installed driver fits vm:darwin/arm64 (this machine's own): https://registry.invalid/drivers/vz.json: no such host
  To fix: connect this machine to the network, set WARDEN_REGISTRIES to a registry it can reach, which can be a directory, or install the driver ahead of time with `warden driver install`
exit 1
$D:

######## case 5: one digit of the digest changed
$D emptied
$D:
15c15
<       "location": "https://github.com/buildwarden/buildwarden-driver-vz/releases/download/v1.0.0-dev.1/warden-driver-vz-darwin-arm64#sha256:ba300fa80eaa2dd504fb17f7c3c600a62277db2b04167d1f4f328ea0e7ed4d35"
---
>       "location": "https://github.com/buildwarden/buildwarden-driver-vz/releases/download/v1.0.0-dev.1/warden-driver-vz-darwin-arm64#sha256:0a300fa80eaa2dd504fb17f7c3c600a62277db2b04167d1f4f328ea0e7ed4d35"

$ <round>/A/warden --color never build --script <round>/build.sh -o <round>/out/b5   (in w)
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)
[warden] vz is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] registry: <round>/reg
[warden] downloading vz 1.0.0-dev.1 for darwin/arm64 from https://github.com/buildwarden/buildwarden-driver-vz/releases/download/v1.0.0-dev.1/warden-driver-vz-darwin-arm64
[warden] ERROR: vz 1.0.0-dev.1 for darwin/arm64: https://github.com/buildwarden/buildwarden-driver-vz/releases/download/v1.0.0-dev.1/warden-driver-vz-darwin-arm64: its SHA-256 is ba300fa80eaa2dd504fb17f7c3c600a62277db2b04167d1f4f328ea0e7ed4d35, and the registry lists 0a300fa80eaa2dd504fb17f7c3c600a62277db2b04167d1f4f328ea0e7ed4d35
  To fix: tell the registry's operator; nothing was installed
exit 1
$D: .lock
total 0
drwxr-xr-x@  3 jeff  staff   96 Dec 28 15:13 .
drwxr-xr-x@ 13 jeff  staff  416 Dec 28 15:13 ..
-rw-------@  1 jeff  staff    0 Dec 28 15:13 .lock

######## case 6: two builds at once
$D emptied
$D:
--- b6a
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)
[warden] vz is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] another warden is changing <round>/D: waiting for it
[warden] vz 1.0.0-dev.1 is installed now, by another warden: using it
[warden] input: script <round>/build.sh (--script)
27.2.1
auto-install build ok
warden: build SUCCEEDED (output: <round>/out/b6a)
b6a exit 0
driver.json of b6a:
{
  "name": "vz",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "<round>/D/warden-driver-vz",
  "sha256": "ba300fa80eaa2dd504fb17f7c3c600a62277db2b04167d1f4f328ea0e7ed4d35",
  "found": "installed",
  "shadowed": []
}
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
--- b6b
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)
[warden] vz is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] registry: https://buildwarden.github.io/buildwarden-registry
[warden] downloading vz 1.0.0-dev.1 for darwin/arm64 from https://github.com/buildwarden/buildwarden-driver-vz/releases/download/v1.0.0-dev.1/warden-driver-vz-darwin-arm64
[warden] installed vz 1.0.0-dev.1: <round>/D/warden-driver-vz
[warden] input: script <round>/build.sh (--script)
27.2.1
auto-install build ok
warden: build SUCCEEDED (output: <round>/out/b6b)
b6b exit 0
driver.json of b6b:
{
  "name": "vz",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "<round>/D/warden-driver-vz",
  "sha256": "ba300fa80eaa2dd504fb17f7c3c600a62277db2b04167d1f4f328ea0e7ed4d35",
  "found": "installed",
  "shadowed": [],
  "installed_from": {
    "registry": "https://buildwarden.github.io/buildwarden-registry",
    "location": "https://github.com/buildwarden/buildwarden-driver-vz/releases/download/v1.0.0-dev.1/warden-driver-vz-darwin-arm64",
    "digest": "sha256:ba300fa80eaa2dd504fb17f7c3c600a62277db2b04167d1f4f328ea0e7ed4d35"
  }
}
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
downloading lines in both: 1
$D: .lock warden-driver-vz

######## case 8
ls: ~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-auto-install/dist/warden-driver-vz: No such file or directory
-rwxr-xr-x@ 1 jeff  staff  11065344 Dec 28 15:11 ~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-auto-install/dist/old/warden-driver-vz
conformance
old
warden
warden-io-darwin-arm64
warden-io-linux-amd64
warden-io-linux-arm64
warden-relay-darwin-arm64
warden-relay-linux-amd64
warden-relay-linux-arm64
$ WARDEN_DRIVER_INSTALL=never dist/warden driver which --driver vz   (WARDEN_DRIVER_DIR an empty directory)
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: driver "vz" is not installed, and WARDEN_DRIVER_INSTALL is "never" (searched PATH, then <round>/D8, where warden installs drivers, then ~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-auto-install/dist, where warden is installed)
  To fix: `warden driver install vz`
exit 1

0
Mon Dec 28 23:13:46 UTC 2026
```

The script of the round:

```sh
#!/bin/bash
# driver-auto-install, macos-vz, cases 1 to 8. Straight from the shell.
cd "$(dirname "$0")" || exit 1
L=$PWD; T=~/buildwarden-loop/.scratch/buildwarden/buildwarden/driver-auto-install
unset WARDEN_REGISTRIES WARDEN_DRIVER_INSTALL WARDEN_CONFIG WARDEN_DRIVER
export PATH=/usr/local/bin:/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin
mkdir -p A D w w3 out reg/drivers logs; cp "$T/dist/warden" A/
A=$L/A; export WARDEN_DRIVER_DIR=$L/D
printf '[drivers]\ninstall = "never"\n' > w3/warden.toml
cat > build.sh <<'X'
#!/bin/sh
set -e
sw_vers -productVersion
curl -fsS -o /dev/null https://example.com/ && echo "auto-install build ok"
X
run() { n=$1; shift; echo; echo "\$ ${*//$L/<round>}"; "$@" > "logs/$n.log" 2>&1; e=$?; cat "logs/$n.log"; echo "exit $e"; }
runin() { d=$1; n=$2; shift 2; echo; echo "\$ ${*//$L/<round>}   (in $d)"; (cd "$d" && "$@") > "logs/$n.log" 2>&1; e=$?; cat "logs/$n.log"; echo "exit $e"; }
dir() { echo "\$D: $(ls -A D | tr '\n' ' ' | sed 's/^$/empty/')"; }
empty() { rm -f D/warden-driver-vz D/.[a-z]*; echo "\$D emptied"; dir; }
rec() { echo "driver.json of $1:"; cat "out/$1/driver.json"; "$A/warden" --color never inspect "out/$1" 2>&1 | grep -E 'SIGNATURES|COMPLETENESS'; }
B() { "$A/warden" --color never build --script "$L/build.sh" -o "$L/out/$1"; }
date -u; echo "PATH holds drivers: $(IFS=:; for p in $PATH; do ls "$p" 2>/dev/null; done | grep -c '^warden')"
curl -fsS https://buildwarden.github.io/buildwarden-registry/drivers/vz.json -o entry.json; cat entry.json
WANT=$(sed -n 's/.*#sha256:\([0-9a-f]*\)".*/\1/p' entry.json); echo; echo "the entry's digest: $WANT"
echo; echo "######## case 1"; dir
runin w which "$A/warden" --color never driver which; dir
runin w doctor "$A/warden" --color never doctor; dir
runin w clean "$A/warden" --color never clean; dir
runin w b1 "$A/warden" --color never build --script "$L/build.sh" -o "$L/out/b1"; dir; ls -la D; rec b1
echo "installed file: $(shasum -a 256 D/warden-driver-vz)"; [ "$(shasum -a 256 D/warden-driver-vz | cut -d' ' -f1)" = "$WANT" ] && echo "the entry's digest: same"
echo; echo "######## case 7: the signature and the entitlement of the downloaded file"
codesign --verify --strict D/warden-driver-vz; echo "codesign --verify --strict: exit $?"; codesign -d --entitlements - D/warden-driver-vz 2>&1 | grep -A2 virtualization; xattr -l D/warden-driver-vz
echo; echo "######## case 2: WARDEN_REGISTRIES=https://registry.invalid"
export WARDEN_REGISTRIES=https://registry.invalid
runin w b2 "$A/warden" --color never build --script "$L/build.sh" -o "$L/out/b2"; unset WARDEN_REGISTRIES
echo "registry: lines: $(grep -c 'registry:' logs/b2.log); installed_from in driver.json: $(grep -c installed_from out/b2/driver.json)"; rec b2
echo; echo "######## case 3: install = \"never\" in warden.toml"; empty
runin w3 b3a "$A/warden" --color never build --script "$L/build.sh" -o "$L/out/b3a"; dir
runin w3 b3i "$A/warden" --color never driver install vz; dir
runin w3 b3b "$A/warden" --color never build --script "$L/build.sh" -o "$L/out/b3b"; dir; rec b3b
echo; echo "######## case 4: not installed, WARDEN_REGISTRIES=https://registry.invalid"; empty
export WARDEN_REGISTRIES=https://registry.invalid
runin w b4 "$A/warden" --color never build --script "$L/build.sh" -o "$L/out/b4"; dir; unset WARDEN_REGISTRIES
echo; echo "######## case 5: one digit of the digest changed"; empty
c=${WANT:0:1}; if [ "$c" = 0 ]; then n=1; else n=0; fi; sed "s/#sha256:$c/#sha256:$n/" entry.json > reg/drivers/vz.json; diff entry.json reg/drivers/vz.json
export WARDEN_REGISTRIES=$L/reg
runin w b5 "$A/warden" --color never build --script "$L/build.sh" -o "$L/out/b5"; dir; ls -la D; unset WARDEN_REGISTRIES
echo; echo "######## case 6: two builds at once"; empty
(cd w && "$A/warden" --color never build --script "$L/build.sh" -o "$L/out/b6a" > "$L/logs/b6a.log" 2>&1; echo "b6a exit $?" > "$L/logs/b6a.exit") & p=$!
(cd w && "$A/warden" --color never build --script "$L/build.sh" -o "$L/out/b6b" > "$L/logs/b6b.log" 2>&1; echo "b6b exit $?" > "$L/logs/b6b.exit") & q=$!
wait $p $q
for x in b6a b6b; do echo "--- $x"; cat logs/$x.log logs/$x.exit; rec $x; done
echo "downloading lines in both: $(cat logs/b6a.log logs/b6b.log | grep -c 'downloading .*from')"; dir
echo; echo "######## case 8"; ls -l "$T/dist/old/warden-driver-vz" "$T/dist/warden-driver-vz"; ls "$T/dist"
echo '$ WARDEN_DRIVER_INSTALL=never dist/warden driver which --driver vz   (WARDEN_DRIVER_DIR an empty directory)'
mkdir -p D8; (cd "$T" && WARDEN_DRIVER_DIR=$L/D8 WARDEN_DRIVER_INSTALL=never dist/warden --color never driver which --driver vz); echo "exit $?"
echo; ps -A -o args | grep -c '[w]arden-driver-vz run'; ls "${TMPDIR%/}" | grep '^warden-vz-'; date -u
```
