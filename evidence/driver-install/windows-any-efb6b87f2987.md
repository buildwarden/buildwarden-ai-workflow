# driver-install, validate/windows-any, at efb6b87f2987: pass

Session `windows-desktop.attended-20261227T212953Z`, 2026-12-27 21:30Z on, machine windows-desktop (x86_64, Windows 11 Pro 10.0.26300). No elevated
step, no permission prompt. The whole round again, since the item took in explicit-build-input; nothing is
carried from debce70.

## Set-up

Worktree detached at efb6b87f29870a1939a1b7e1feb954f2a1ce962b, clean. `make build` exits 0, and so do `make test`'s
two commands, `go test ./...` in the root and in `tools/tier1`.

## Cases

1. `make conformance TARGETS=warden-client`: exit 0. driver-registry v0.1.0, conformance v0.3.0: 25 passed, 0
   failed, 0 not applicable. Pass.
2. The design's "Native", by `native.sh` below: the stand-in driver `./conformance/driver/fake`, as 1.0.0 and 1.1.0 in
   one directory registry with their digests, `WARDEN_DRIVER_DIR` and `LOCALAPPDATA` in a scratch folder. Every build
   names its input. The fake's stub relay was put beside the installed file by hand, as the item's own tests do.
   - `install fake@1.0.0`: exit 0. `driver list`: 1.0.0, `installed`. Pass.
   - A build with `--dockerfile`: exit 0. `driver.json` has the installed file, `installed` and 1.0.0's digest. Pass.
   - `outdated`: 1.0.0 against 1.1.0. Pass.
   - During a build (`--script`, `--image alpine:3.21`), `upgrade fake` and `uninstall fake` exit 1: `build nsft77cv is
     running with fake 1.0.0` and `build nsft77cv is running with fake`. The file is unchanged and runs. The build was still
     running after both, and finished: exit 0. Pass.
   - `windows-any`'s own: the installed file started by hand, with no build. `upgrade fake` and `uninstall fake` exit 1:
     `...\warden-driver-fake.exe is in use`, `To fix: end the program that runs it`. The file is still there,
     unchanged, and runs. Pass.
   - Once that ended, `upgrade`: exit 0, 1.1.0. A build with `--script` and `--image` then exits 0, and `driver.json` has
     1.1.0 and its digest. Pass.
   - `uninstall fake`: exit 0, `no driver fake is left`. `driver which --driver fake` then exits 1 and names the folder.
     Pass.

A first run of the script failed at its first build: its Dockerfile, from the round at debce70, was `FROM scratch`,
which explicit-build-input refuses by design (`names no image to run its steps in`, `give it a FROM image`). It now
says `FROM alpine:3.21`, and the whole script was run again; the results above are that run's.

Every case of this host ran. The registry was a directory in the by-hand cases; `https` is covered by the suite alone.
No process was left, and nothing was written to the user's own `%LOCALAPPDATA%\warden\drivers` or `registries`.

## native.sh

```sh
#!/bin/bash
# driver-install, "Native", windows-any: a directory registry of two versions of
# the stand-in driver. Usage: native.sh <worktree> <new scratch directory>
K=$1; T=$2; mkdir -p "$T"/{reg/drivers,reg/files,drivers,cache,tmp,quick,slow}
w() { cygpath -w "$1"; }
cd "$K" && cp dist/warden dist/warden.exe
for v in 1.0.0 1.1.0; do go build -ldflags "-X main.version=$v" -o "$T/reg/files/fake-$v" ./conformance/driver/fake || exit 9; done
go build -o "$T/stubrelay.exe" ./conformance/driver/stubrelay || exit 9
entries=
for v in 1.0.0 1.1.0; do
  cp "$T/reg/files/fake-$v" "$T/tmp/d.exe"; sum=$(sha256sum "$T/tmp/d.exe" | cut -c1-64)
  e=$("$T/tmp/d.exe" describe | jq -c --arg l "../files/fake-$v#sha256:$sum" '{name,version,spec_version,host,guests,external} | with_entries(select(.value!=null)) + {location:$l}')
  entries="$entries${entries:+,}$e"; echo "fake $v sha256 $sum"
done
rm "$T/tmp/d.exe"
echo "{\"registry_version\":1,\"name\":\"fake\",\"entries\":[$entries]}" > "$T/reg/drivers/fake.json"
printf 'FROM alpine:3.21\nRUN # stub: output started\n' > "$T/quick/Dockerfile"
printf '# stub: output started\n# stub: sleep 25s\n# stub: output finished\n' > "$T/slow/build.sh"
printf '# stub: output started\n' > "$T/quick/build.sh"
D() { echo --dockerfile "$(w "$T/$1/Dockerfile")"; }
S() { echo --script "$(w "$T/$1/build.sh")" --image alpine:3.21; }
export WARDEN_REGISTRIES=$(w "$T/reg") WARDEN_DRIVER_DIR=$(w "$T/drivers") LOCALAPPDATA=$(w "$T/cache")
F="$T/drivers/warden-driver-fake.exe"; cd "$T"
W() { echo; echo "\$ warden $*"; "$K/dist/warden.exe" "$@" 2>&1; echo "exit $?"; }
# build <output> <directory> <its input, D or S>: the scratch path has no spaces
build() { W build --driver fake $($3 $2) --tmpdir "$(w "$T/tmp")" --output "$(w "$T/$1")" "$(w "$T/$2")"; }
installed() { echo "file: $(sha256sum "$F" | cut -c1-64), $("$F" describe | jq -r .version)"; }

echo "== 1 install, list, build"
W driver install fake@1.0.0; cp stubrelay.exe drivers/; W driver list; W driver which --driver fake --json
build out1 quick D; cat out1/driver.json; echo
echo; echo "== 2 upgrade and uninstall during a build"
build out2 slow S > slow.log & b=$!
for i in $(seq 60); do grep -q '^started' slow.log && break; sleep 0.5; done
W driver outdated; W driver upgrade fake; W driver uninstall fake; installed
grep -q '^finished' slow.log && echo "THE BUILD ENDED FIRST" || echo "the build is still running"
wait $b; cat slow.log
echo; echo "== 3 the installed file started by hand, with no build"
sleep 60 | "$F" run > hand.log 2>&1 & sleep 1.5
powershell -NoProfile -Command "Get-Process warden-driver-fake | Select-Object -Expand Path"
W driver upgrade fake; W driver uninstall fake; installed
powershell -NoProfile -Command "Get-Process warden-driver-fake | Where-Object Path -eq '$(w "$F")' | Stop-Process"
echo; echo "== 4 upgrade, build, uninstall"
W driver upgrade; W driver list; W driver outdated; build out4 quick S; cat out4/driver.json; echo
W driver uninstall fake; W driver which --driver fake; ls -A drivers
```

## Its output

```
fake 1.0.0 sha256 d868b39ffc74284379d742f53205efcd90c3872a312a5aac6820c67876d51b70
fake 1.1.0 sha256 a2159331f0376bd7f4fea798823b7b111a36b2c1e5de0139ee6ac3c875a4b2af
== 1 install, list, build

$ warden driver install fake@1.0.0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] registry: C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\reg
[warden] copying fake 1.0.0 for windows/amd64 from C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\reg\files\fake-1.0.0
[warden] installed fake 1.0.0: C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\drivers\warden-driver-fake.exe
exit 0

$ warden driver list
NAME           VERSION  RUNS                                                                                                             FOUND
container      dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden\driver-install\dist\warden-driver-container.exe  beside warden
qemu           dev      (the old copy compiled into warden)                                                                              linked
vz             -        -                                                                                                                not found
hyperv         dev      (the old copy compiled into warden)                                                                              linked
firecracker    dev      (the old copy compiled into warden)                                                                              linked
fake           1.0.0    C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\drivers\warden-driver-fake.exe                                    installed
warden driver install puts drivers in C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0

$ warden driver which --driver fake --json
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
{"guest":"container:linux/amd64","guest_source":"the driver's first","driver":"fake","driver_source":"--driver","candidates":[{"name":"fake","path":"C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r28\\n3\\drivers\\warden-driver-fake.exe","found":"installed","state":"selected","reason":""}]}
exit 0

$ warden build --driver fake --dockerfile C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\quick\Dockerfile --tmpdir C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\tmp --output C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\out1 C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\quick
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: fake for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\quick\Dockerfile (--dockerfile)
started
fake: hello, build rp8w4osd
warden: build SUCCEEDED (output: C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\out1)
exit 0
{
  "name": "fake",
  "version": "1.0.0",
  "contract": 1,
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r28\\n3\\drivers\\warden-driver-fake.exe",
  "sha256": "d868b39ffc74284379d742f53205efcd90c3872a312a5aac6820c67876d51b70",
  "found": "installed",
  "shadowed": []
}


== 2 upgrade and uninstall during a build

$ warden driver outdated
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
NAME  INSTALLED  NEWEST  REGISTRY
fake  1.0.0      1.1.0   C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\reg
as read on 2026-12-27 13:34: warden driver refresh reads the registries again
exit 0

$ warden driver upgrade fake
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: build nsft77cv is running with fake 1.0.0
  To fix: wait for the build, or stop it
exit 1

$ warden driver uninstall fake
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: build nsft77cv is running with fake
  To fix: wait for the build, or stop it
exit 1
file: d868b39ffc74284379d742f53205efcd90c3872a312a5aac6820c67876d51b70, 1.0.0
the build is still running

$ warden build --driver fake --script C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\slow\build.sh --image alpine:3.21 --tmpdir C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\tmp --output C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\out2 C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\slow
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: fake for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\slow\build.sh in alpine:3.21 (--script, --image)
fake: hello, build nsft77cv
started
finished
warden: build SUCCEEDED (output: C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\out2)
exit 0

== 3 the installed file started by hand, with no build
C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\drivers\warden-driver-fake.exe

$ warden driver upgrade fake
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\drivers\warden-driver-fake.exe is in use
  To fix: end the program that runs it
exit 1

$ warden driver uninstall fake
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\drivers\warden-driver-fake.exe is in use
  To fix: end the program that runs it
exit 1
file: d868b39ffc74284379d742f53205efcd90c3872a312a5aac6820c67876d51b70, 1.0.0

== 4 upgrade, build, uninstall

$ warden driver upgrade
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] registry: C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\reg
[warden] copying fake 1.1.0 for windows/amd64 from C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\reg\files\fake-1.1.0
[warden] installed fake 1.1.0: C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\drivers\warden-driver-fake.exe
[warden] as read on 2026-12-27 13:34: warden driver refresh reads the registries again
exit 0

$ warden driver list
NAME           VERSION  RUNS                                                                                                             FOUND
container      dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden\driver-install\dist\warden-driver-container.exe  beside warden
qemu           dev      (the old copy compiled into warden)                                                                              linked
vz             -        -                                                                                                                not found
hyperv         dev      (the old copy compiled into warden)                                                                              linked
firecracker    dev      (the old copy compiled into warden)                                                                              linked
fake           1.1.0    C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\drivers\warden-driver-fake.exe                                    installed
warden driver install puts drivers in C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0

$ warden driver outdated
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
every installed driver is the newest its registry has
as read on 2026-12-27 13:34: warden driver refresh reads the registries again
exit 0

$ warden build --driver fake --script C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\quick\build.sh --image alpine:3.21 --tmpdir C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\tmp --output C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\out4 C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\quick
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: fake for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\quick\build.sh in alpine:3.21 (--script, --image)
fake: hello, build jxmwtx6z
started
warden: build SUCCEEDED (output: C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\out4)
exit 0
{
  "name": "fake",
  "version": "1.1.0",
  "contract": 1,
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r28\\n3\\drivers\\warden-driver-fake.exe",
  "sha256": "a2159331f0376bd7f4fea798823b7b111a36b2c1e5de0139ee6ac3c875a4b2af",
  "found": "installed",
  "shadowed": []
}


$ warden driver uninstall fake
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] removed fake: C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\drivers\warden-driver-fake.exe
[warden] no driver fake is left
exit 0

$ warden driver which --driver fake
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: driver "fake" not found (searched PATH, then C:\Users\jeff\buildwarden-loop\.scratch\r28\n3\drivers, where warden installs drivers, then C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden\driver-install\dist, where warden is installed)
  To fix: install it with `warden driver install fake`, put warden-driver-fake.exe on PATH or beside warden, or name its file: --driver /path/to/warden-driver-fake.exe. `warden driver list` shows the drivers warden can find
exit 1
.lock
stubrelay.exe
```

(Without the fake's lines of its settings and its teardown.)

## The suite

```
driver-registry v0.1.0, conformance v0.3.0, against tools/conformance/targets/warden-client.toml (client, exec)
pass	driver-registry v0.1.0	conformance v0.3.0	base-forms	REG-1 REG-2 REG-3
pass	driver-registry v0.1.0	conformance v0.3.0	refuses-other-bases	REG-1
pass	driver-registry v0.1.0	conformance v0.3.0	no-redirect-to-http	REG-3
pass	driver-registry v0.1.0	conformance v0.3.0	content-type-unread	REG-5
pass	driver-registry v0.1.0	conformance v0.3.0	no-such-driver	REG-4
pass	driver-registry v0.1.0	conformance v0.3.0	relays-unread	REG-6
pass	driver-registry v0.1.0	conformance v0.3.0	names-file-unneeded	REG-9
pass	driver-registry v0.1.0	conformance v0.3.0	newest	REG-13 REG-32 REG-34
pass	driver-registry v0.1.0	conformance v0.3.0	none-qualifies	REG-32 REG-34
pass	driver-registry v0.1.0	conformance v0.3.0	exact-version	REG-33
pass	driver-registry v0.1.0	conformance v0.3.0	yanked-version	REG-33
pass	driver-registry v0.1.0	conformance v0.3.0	location-forms	REG-24
pass	driver-registry v0.1.0	conformance v0.3.0	digest-differs	REG-26 REG-41
pass	driver-registry v0.1.0	conformance v0.3.0	digest-of-another-form	REG-26
pass	driver-registry v0.1.0	conformance v0.3.0	digest-absent	REG-27
pass	driver-registry v0.1.0	conformance v0.3.0	statement-differs	REG-28
pass	driver-registry v0.1.0	conformance v0.3.0	refuses-a-bad-file	REG-5 REG-38
pass	driver-registry v0.1.0	conformance v0.3.0	refuses-a-file-with-a-bad-entry	REG-38
pass	driver-registry v0.1.0	conformance v0.3.0	ignores-unknown-members	REG-39
pass	driver-registry v0.1.0	conformance v0.3.0	passes-over-unknown-values	REG-40
pass	driver-registry v0.1.0	conformance v0.3.0	accepts-4-mib	REG-42
pass	driver-registry v0.1.0	conformance v0.3.0	first-registry-owns	REG-4 REG-35
pass	driver-registry v0.1.0	conformance v0.3.0	failure-is-the-outcome	REG-4 REG-36
pass	driver-registry v0.1.0	conformance v0.3.0	no-substitute-from-another-registry	REG-41
pass	driver-registry v0.1.0	conformance v0.3.0	bounded-wait	REG-44
driver-registry v0.1.0, conformance v0.3.0, against tools/conformance/targets/warden-client.toml: 25 passed, 0 failed, 0 not applicable
specification        version  harness  passed failed  n/a  result
driver-registry      v0.1.0   v0.3.0       25      0    0  ok
conformance: every suite passed against every target that ran: warden-client
```
