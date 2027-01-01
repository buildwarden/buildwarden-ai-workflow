# round-container: validate/container-any at driver-container 5ec9edff16f1: pass

Worker `host:container-any/windows-desktop.attended-20270101T154140Z`, 2027-01-01 15:42 to 16:05Z, unattended, not elevated. Machine windows-desktop (x86_64, Windows 11 Pro
10.0.26300, Git Bash). Worktree detached and clean at buildwarden-driver-container
5ec9edff16f1b2021a14709d4e8a40b5efa1ae14 (PR 17). Release files: artifact `release` of dry run 53152654910, at the same head.

**Runtime: podman only** (client 5.8.3, rootless, in its WSL machine). No docker here, and finch is not covered on
Windows. No `WARDEN_*` variable was set but where a case sets one, and no other `warden-driver-*` was on `PATH`.
`warden` is `make warden`'s, from module buildwarden v0.7.0-dev.11; it prints `dev` as its version, as that target sets none.

## Result: every case AGENTS.md asks of podman passes

- **Set-up**: `make build`, `make warden`, `make test`: exit 0.
- **Host**: `driver list`, `driver which`, `doctor` (ends `ok`), builds with `inspect`, `clean`.
- **Relay 1 to 4**: the first build prints `Downloading relay 1.0.0-dev.2` and builds its image, the second prints neither.
  Nothing had to be removed first: this release's Linux relay and its image were not on the machine. The cached relay is
  sha256 e387532b2288699148a13c547be9954533b605907e9ddcbc61b5f63a9809c1fb, the release's file. Each `relay.log` names
  1.0.0-dev.2. For the image with no entry point, podman's own `run` exits 127.
- **Input 1 to 4, names 1 to 4**: as AGENTS.md has them. Podman was stopped at the start, for names 4.
- **One file 1 to 4**: as AGENTS.md has them.
- **A release's file**, `warden-driver-container-windows-amd64.exe`, sha256
  d09699a9e5036f42c75c3a4cf4d6c944ba257fd141978bbddda910e20319558f: 1, the check passes for finch, podman and docker, each
  `describe was run`; 2, `--tier static` exit 0, alone in a directory; 3, `driver list` shows it as 0.0.0-dryrun, `doctor` ends
  `ok`, and the build fails as it pulls `ghcr.io/buildwarden/holder@sha256:72864ff3...`, with nothing built or left; 4, with
  the published holder, which was not here before, both builds pass with `inspect`, and the second adds no image.
- **Interruptions**: Ctrl-C 130, driver killed 1, warden killed. No container or network left; `clean` removed one resource.
- **`make driver-conformance RUNTIME=podman`**, with AGENTS.md's flags: exit 0.
- **`make build-link RUNTIME=podman`**: exit 0; shell mode's two cases are not run on Windows by their nature.

**Asked for besides: an HTTPS fetch on other distributions.** Both pass, with every signature valid and all channels closed:
`debian:bookworm-slim`, which has no `ca-certificates` package, after `apt-get install curl`; and `rockylinux:9` (9.9, of the
Red Hat family) with its own curl.

Not run: docker (absent). Docker Hub's limit did not matter: every base image came from public.ecr.aws.

## Note

- Release case 3 and names 2 by path end with `This is a bug in the driver ... report it`, for a pull that failed and
  for a file with the wrong name. The case's own words are there. The first was noted in container-release's round too.

## The machine at the end

Podman's machine is stopped again, as found. Its images, volumes, networks and containers are the same as before: what this
round added was removed. The relay stays in warden's cache.

## lib.sh

```sh
L=/c/Users/jeff/buildwarden-loop; O=$L/.scratch/r40; OW=$(cygpath -m $O)
N=$L/.scratch/buildwarden/buildwarden-driver-container/round-container; M=$L/.scratch/buildwarden/buildwarden/round-container
unset WARDEN_CTR_CLI; cd $O/cases
# r <name> <command...>: its output, exit code and seconds go to the log
r() { local n=$1 s; shift; s=$(date +%s); echo "== $n: $(echo "$*" | sed "s|$N|N|g; s|$M|M|g; s|$O|R|g; s|$OW|R|g")"; "$@" 2>&1 | tr -d '\r'; echo "exit ${PIPESTATUS[0]} in $(( $(date +%s)-s ))s"; }
none() { for d in "$@"; do [ -e $O/out/$d ] && echo "LEFT out/$d: $(ls $O/out/$d | tr '\n' ' ')" || echo "no output directory $d"; done; }
left() { echo "containers: [$(podman ps -aq | tr '\n' ' ')] networks: [$(podman network ls --format '{{.Name}}' | tr '\n' ' ')]"; }
```

## 1-stopped.sh

```sh
. /c/Users/jeff/buildwarden-loop/.scratch/r40/lib.sh
r list $N/dist/warden.exe driver list
r which $N/dist/warden.exe driver which --guest container:linux --json
r names4-podman-stopped $N/dist/warden.exe build --driver podman --dockerfile df/Dockerfile --output $OW/out/stopped df; none stopped
r names4-none-named $N/dist/warden.exe build --guest container:linux --dockerfile df/Dockerfile --output $OW/out/stopped2 df; none stopped2
r doctor-stopped $N/dist/warden.exe doctor --driver podman
r names1-docker $N/dist/warden.exe build --driver docker --dockerfile df/Dockerfile --output $OW/out/nodocker df; none nodocker
mkdir -p $O/oldname; cp $N/dist/warden-driver-podman.exe $O/oldname/warden-driver-container.exe
r names3-env env WARDEN_CTR_CLI=podman $N/dist/warden.exe build --driver podman --dockerfile df/Dockerfile --output $OW/out/s1 df; none s1
printf '[driver.container]\nrelay_image = "localhost/x:v1"\n' > $O/old-key.toml
r names3-key $N/dist/warden.exe build --driver podman --config $OW/old-key.toml --dockerfile df/Dockerfile --output $OW/out/s2 df; none s2
r names3-flag $N/dist/warden.exe build --driver podman --runtime podman --dockerfile df/Dockerfile --output $OW/out/s3 df; none s3
( export PATH="$O/oldname:$PATH"; r names2-list $N/dist/warden.exe driver list; r names2 $N/dist/warden.exe build --driver container --dockerfile df/Dockerfile --output $OW/out/oldname df; none oldname )
```

## 1b.sh

```sh
. /c/Users/jeff/buildwarden-loop/.scratch/r40/lib.sh
r names2-path $N/dist/warden.exe build --driver "$(cygpath -w $O/oldname/warden-driver-container.exe)" --dockerfile df/Dockerfile --output $OW/out/oldpath df; none oldpath
```

## 2-main.sh

```sh
. /c/Users/jeff/buildwarden-loop/.scratch/r40/lib.sh; W=$N/dist/warden.exe
i() { r inspect-$1 $W inspect $OW/out/$1 | grep -E '^==|^exit|SIGNATURES|COMPLETENESS|example.com|LEDGER'; head -1 $O/out/$1/relay.log; }
j() { grep -E '"(name|path|found|sha256)"' $O/out/$1/driver.json; }
date -u; echo "## host"; r doctor $W doctor --driver podman; left
echo "## relay 1"
( while [ ! -e $O/stop-watch ]; do podman ps -a --format '{{.Image}}'; sleep 1; done | sort | uniq -c > $O/images-used.txt ) &
r c1-1 $W build --driver podman --dockerfile c1/Dockerfile --output $OW/out/c1-1 c1; i c1-1; j c1-1
touch $O/stop-watch
r c1-2 $W build --driver podman --dockerfile c1/Dockerfile --output $OW/out/c1-2 c1; i c1-2; left
r none-named $W build --guest container:linux --dockerfile df/Dockerfile --output $OW/out/none-named df; j none-named
echo "## input"
r in-si $W build --driver podman --script si/build.sh --image public.ecr.aws/docker/library/alpine:3.20 --output $OW/out/in-si si; j in-si
( export WARDEN_RELAY_IMAGE=localhost/r40-no-such-relay:v0; r in-norelay $W build --driver podman --dockerfile df/Dockerfile --output $OW/out/in-norelay df )
( export WARDEN_IMAGE=localhost/r40-unused:v0; r in-unused $W build --driver podman --dockerfile df/Dockerfile --output $OW/out/in-unused df; head -1 $O/out/in-unused/relay.log )
r in-sonly $W build --driver podman --script si/build.sh --output $OW/out/in-sonly si
r in-ionly $W build --driver podman --image public.ecr.aws/docker/library/alpine:3.20 --output $OW/out/in-ionly si
( cd both; ls; r in-none $W build --driver podman --output $OW/out/in-none )
none in-sonly in-ionly in-none; left
echo "## relay 2 to 4"
for c in r2a r2b; do r $c $W build --driver podman --config $OW/$c.toml --dockerfile c1/Dockerfile --output $OW/out/$c c1; i $c; done
r relimg podman build -q -t localhost/r40-relay:v1 $OW/relimg
r r3a $W build --driver podman --config $OW/r3a.toml --dockerfile c1/Dockerfile --output $OW/out/r3a c1; i r3a
r r3b $W build --driver podman --config $OW/r3b.toml --dockerfile df/Dockerfile --output $OW/out/r3b df
r r3c $W build --driver podman --config $OW/r3c.toml --dockerfile df/Dockerfile --output $OW/out/r3c df
MSYS2_ARG_CONV_EXCL='*' r r3c-run podman run --rm public.ecr.aws/docker/library/alpine:3.20 --mode=container --claim-addr=0.0.0.0:8301 --build-if=eth0
for c in r4a r4b; do r $c $W build --driver podman --config $OW/$c.toml --dockerfile df/Dockerfile --output $OW/out/$c df; done; none r4a r4b; left
date -u
```

## 3-onefile.sh

```sh
. /c/Users/jeff/buildwarden-loop/.scratch/r40/lib.sh
HO=$(grep -o "localhost/warden-holder:[0-9a-f]*" $O/events.txt | sort -u); NE=$(grep -o "localhost/warden-netns:[0-9a-f]*" $O/events.txt | sort -u)  # the images the c1 build made containers of
echo "holder $HO netns $NE"
T=$O/one; mkdir -p $T/{alone,w,distcopy,plain,}; P=github.com/buildwarden/buildwarden-driver-container/internal/container
( cd $N; go build -tags guestfiles -ldflags "-X $P.holderImageRef=$HO -X $P.netnsImageRef=$NE" -o $T/alone/warden-driver-podman.exe ./cmd/warden-driver-container; echo "build 1: $?"; go build -o $T/plain/warden-driver-podman.exe ./cmd/warden-driver-container; echo "build 4: $?" )
cp $N/dist/warden.exe $T/w/; cp $N/dist/warden-driver-podman.exe $T/distcopy/
BASE="/c/Program Files/RedHat/Podman:/c/WINDOWS/system32:/c/WINDOWS:/c/WINDOWS/System32/WindowsPowerShell/v1.0:/usr/bin:/bin"
one() { n=$1; d=$2; ( export PATH="$T/$d:$BASE"; which go || echo "no go on PATH"; r $n-list $T/w/warden.exe driver list | grep -E '^==|^podman|^exit'; r $n-doctor $T/w/warden.exe doctor --driver podman; podman images -q | sort > $T/i0; r $n $T/w/warden.exe build --driver podman --dockerfile c1/Dockerfile --output $OW/out/$n c1 | grep -vE '^(Copying|Writing|Getting|Trying|\([0-9]|fetch|Executing b|Executing c)'; [ -e $O/out/$n/relay.log ] && r $n-inspect $T/w/warden.exe inspect $OW/out/$n | grep -E '^==|^exit|SIGNATURES|COMPLETENESS'; grep -E '"(path|found)"' $O/out/$n/driver.json; podman images -q | sort | diff $T/i0 - && echo "no image built"; echo "in $d: $(ls $T/$d | tr '\n' ' ')"; left ); }
echo "## 1"; one of1 alone; echo "## 2"; mkdir -p $T/junk; cp $T/alone/*.exe $T/junk/; echo junk > $T/junk/warden-io; one of2 junk; echo "## 3"; one of3 distcopy; echo "## 4"; one of4 plain
```

## 3b-release.sh

```sh
. /c/Users/jeff/buildwarden-loop/.scratch/r40/lib.sh; cd $N; R=dist/release; A=$O/rel/alone; mkdir -p $A $O/rel/w
echo "## 1"; for n in finch podman docker; do r check-$n go tool driver-release check $R/registry-entry-$n-windows-amd64.json $R/warden-driver-container-windows-amd64.exe; done
echo "## 2"; cp $R/warden-driver-container-windows-amd64.exe $A/warden-driver-podman.exe
r rel-static make driver-conformance DRIVER="$(cygpath -m $A)/warden-driver-podman.exe" DRIVER_CONFORMANCE_FLAGS="--tier static"
echo "## 3"; imgs() { podman images -a --no-trunc --format '{{.ID}} {{.Repository}}:{{.Tag}}' | sort; }; imgs > $O/rel/i0
( cd $O/cases; export PATH="$A:$PATH"; r rel-list $N/dist/warden.exe driver list; r rel-doctor $N/dist/warden.exe doctor --driver podman
r rel-build $N/dist/warden.exe build --driver podman --dockerfile df/Dockerfile --output $OW/out/rel-build df ); grep -E '"(version|path|found|sha256)"' $O/out/rel-build/driver.json
imgs | diff $O/rel/i0 - && echo "no image built or pulled"; left
echo "## 4"; PUB=ghcr.io/buildwarden/holder@sha256:c0abf7ad061cc7f010650ac3dd39f0abc1e075b595ed6086f5e1f5de294245d3; NET=$(grep -o "localhost/warden-netns:[0-9a-f]*" $O/events.txt | sort -u)
podman image exists $PUB; echo "published holder here before: exit $? (1 is no)"; podman images --digests | grep ghcr.io || echo "no ghcr.io image"
r native-make make build VERSION=0.0.0-native HOLDER_IMAGE=$PUB NETNS_IMAGE=$NET
cd $O/cases; for i in 1 2; do imgs > $O/rel/i$i; r native-$i $N/dist/warden.exe build --driver podman --dockerfile c1/Dockerfile --output $OW/out/native-$i c1; r native-$i-inspect $N/dist/warden.exe inspect $OW/out/native-$i; grep -E '"(version|sha256)"' $O/out/native-$i/driver.json; imgs | diff $O/rel/i$i - && echo "no image added by build $i"; done
podman image exists $PUB; echo "published holder here after: exit $?"; podman images --digests | grep ghcr.io; left
cd $N; r dev-again make build; r dev-list $N/dist/warden.exe driver list; git status --porcelain
```

## 4-int.sh

```sh
. /c/Users/jeff/buildwarden-loop/.scratch/r40/lib.sh; W=$N/dist/warden.exe; NW=$(cygpath -m $N); MW=$(cygpath -m $M)
export PATH="$N/dist:$PATH"
int() { x=$1; mode=$2; w=$3; shift 3; echo "== int-$x-$mode"; $O/interrupt.exe -mode $mode -log $OW/int-$x-$mode.log -- $w build "$@" --dockerfile slow/Dockerfile --output $OW/out/int-$x-$mode slow; echo "helper exit $?"; tr -d '\r' < $O/int-$x-$mode.log.helper | grep -E 'Terminate|Generate|exit code|alive|before the pattern'; grep -E 'Interrupted|interrupted|ERROR|FAILED|To fix' $O/int-$x-$mode.log | cut -c1-300; left; }
for m in ctrlc kill-driver kill-warden; do int new $m $NW/dist/warden.exe --driver podman; done
r clean-new $W clean --driver podman; left
```

## 5-suites.sh

```sh
. /c/Users/jeff/buildwarden-loop/.scratch/r40/lib.sh; cd $N
s() { n=$1; shift; { echo "\$ $*"; date -u; "$@"; echo "exit $?"; date -u; left; } > $O/$n.log 2>&1; echo "$n $(grep '^exit' $O/$n.log)"; }
s 5-conf-podman make driver-conformance RUNTIME=podman DRIVER_CONFORMANCE_FLAGS="--base-image public.ecr.aws/docker/library/alpine:3.20 --skip shell"
s 5-build-link make build-link RUNTIME=podman
```

## 6-https.sh

```sh
. /c/Users/jeff/buildwarden-loop/.scratch/r40/lib.sh; W=$N/dist/warden.exe
for d in deb rh; do cat $d/Dockerfile; r $d $W build --driver podman --dockerfile $d/Dockerfile --output $OW/out/$d $d; r $d-inspect $W inspect $OW/out/$d | grep -E '^==|^exit|SIGNATURES|COMPLETENESS|https://example|LEDGER'; head -1 $O/out/$d/relay.log; done; left
```

## all.sh

```sh
O=/c/Users/jeff/buildwarden-loop/.scratch/r40; cd $O; date -u
podman machine start > start.log 2>&1; echo "start $?"
imgs() { podman images -a --no-trunc --format '{{.ID}} {{.Repository}}:{{.Tag}}' | sort; }
imgs > images-before.txt; podman volume ls -q > volumes-before.txt; podman ps -aq > ps-before.txt; podman network ls --format '{{.Name}}' > net-before.txt
T=$(date -u +%Y-%m-%dT%H:%M:%SZ)
bash 2-main.sh > 2-main.log 2>&1; echo "main done $(date -u +%T)"
podman events --since $T --stream=false --filter type=container --filter event=create --format '{{.Image}}' | tr -d '\r' | sort | uniq -c > events.txt; cat events.txt
bash 3-onefile.sh > 3-onefile.log 2>&1; echo "onefile done $(date -u +%T)"
bash 3b-release.sh > 3b-release.log 2>&1; echo "release done $(date -u +%T)"
bash 4-int.sh > 4-int.log 2>&1; echo "int done $(date -u +%T)"
bash 6-https.sh > 6-https.log 2>&1; echo "https done $(date -u +%T)"
bash 5-suites.sh; date -u; imgs > images-after.txt
```

## Output: 1-stopped

```
== list: N/dist/warden.exe driver list
NAME           VERSION  RUNS                                                                                                                            FOUND
finch          dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\round-container\dist\warden-driver-finch.exe   beside warden
podman         dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\round-container\dist\warden-driver-podman.exe  beside warden
docker         dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\round-container\dist\warden-driver-docker.exe  beside warden
qemu           -        -                                                                                                                               not found
vz             -        -                                                                                                                               not found
hyperv         -        -                                                                                                                               not found
firecracker    -        -                                                                                                                               not found
warden driver install puts drivers in C:\Users\jeff\AppData\Local\warden\drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0 in 0s
== which: N/dist/warden.exe driver which --guest container:linux --json
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
{"guest":"container:linux/amd64","guest_source":"--guest","driver":"podman","driver_source":"first that fits","candidates":[{"name":"vz","path":"","found":"","state":"passed-over","reason":"not installed","version":"","registry":""},{"name":"hyperv","path":"","found":"","state":"passed-over","reason":"not installed","version":"","registry":""},{"name":"firecracker","path":"","found":"","state":"passed-over","reason":"not installed","version":"","registry":""},{"name":"qemu","path":"","found":"","state":"passed-over","reason":"not installed","version":"","registry":""},{"name":"finch","path":"C
exit 0 in 0s
== names4-podman-stopped: N/dist/warden.exe build --driver podman --dockerfile df/Dockerfile --output R/out/stopped df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile)
[warden] driver podman: container runtime podman is installed but not running (`podman version --format '{{.Server.Version}}'` failed)
warden: build FAILED
[warden] ERROR: container runtime podman is installed but not running (`podman version --format '{{.Server.Version}}'` failed)
  To fix: start its machine: podman machine start (or podman machine init the first time), or choose another of finch, podman and docker with --driver; warden doctor --driver podman checks it
exit 1 in 1s
LEFT out/stopped: driver.json inputs
== names4-none-named: N/dist/warden.exe build --guest container:linux --dockerfile df/Dockerfile --output R/out/stopped2 df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: first that fits; guest: --guest)
[warden] input: df/Dockerfile (--dockerfile)
[warden] driver podman: container runtime podman is installed but not running (`podman version --format '{{.Server.Version}}'` failed)
warden: build FAILED
[warden] ERROR: container runtime podman is installed but not running (`podman version --format '{{.Server.Version}}'` failed)
  To fix: start its machine: podman machine start (or podman machine init the first time), or choose another of finch, podman and docker with --driver; warden doctor --driver podman checks it
exit 1 in 1s
LEFT out/stopped2: driver.json inputs
== doctor-stopped: N/dist/warden.exe doctor --driver podman
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 177 to send (31 from the user's ROOT store, 146 from Windows' full list); 375 left out
[warden] driver podman: container runtime podman is installed but not running (`podman version --format '{{.Server.Version}}'` failed)
[warden] ERROR: container runtime podman is installed but not running (`podman version --format '{{.Server.Version}}'` failed)
  To fix: start its machine: podman machine start (or podman machine init the first time), or choose another of finch, podman and docker with --driver
exit 1 in 0s
== names1-docker: N/dist/warden.exe build --driver docker --dockerfile df/Dockerfile --output R/out/nodocker df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: driver "docker": docker is not on PATH
  To fix: see https://github.com/buildwarden/buildwarden-driver-container/blob/main/docs/guide.md#requirements
exit 1 in 0s
no output directory nodocker
== names3-env: env WARDEN_CTR_CLI=podman N/dist/warden.exe build --driver podman --dockerfile df/Dockerfile --output R/out/s1 df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: podman does not read the settings of the old container driver:
  WARDEN_CTR_CLI: unset it, and name the runtime as the driver, as --driver podman
  To fix: change each as its line says
exit 1 in 0s
no output directory s1
== names3-key: N/dist/warden.exe build --driver podman --config R/old-key.toml --dockerfile df/Dockerfile --output R/out/s2 df
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r40\old-key.toml (--config)
[warden] ERROR: podman does not read the settings of the old container driver:
  [driver.container] relay_image in C:\Users\jeff\buildwarden-loop\.scratch\r40\old-key.toml: write it as [driver.podman] relay_image
  To fix: change each as its line says
exit 1 in 0s
no output directory s2
== names3-flag: N/dist/warden.exe build --driver podman --runtime podman --dockerfile df/Dockerfile --output R/out/s3 df
[warden] ERROR: unknown flag --runtime for driver "podman"
  To fix: name the runtime as the driver: --driver podman
exit 1 in 0s
no output directory s3
== names2-list: N/dist/warden.exe driver list
NAME           VERSION  RUNS                                                                                                                            FOUND
finch          dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\round-container\dist\warden-driver-finch.exe   beside warden
podman         dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\round-container\dist\warden-driver-podman.exe  beside warden
docker         dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\round-container\dist\warden-driver-docker.exe  beside warden
qemu           -        -                                                                                                                               not found
vz             -        -                                                                                                                               not found
hyperv         -        -                                                                                                                               not found
firecracker    -        -                                                                                                                               not found
warden driver install puts drivers in C:\Users\jeff\AppData\Local\warden\drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0 in 1s
== names2: N/dist/warden.exe build --driver container --dockerfile df/Dockerfile --output R/out/oldname df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: --driver is "container", which warden no longer runs: it is now three drivers, finch, podman and docker, each named for its container runtime
  To fix: name the runtime you have, as --driver docker; or name no driver and ask for a Linux container with --guest container:linux
exit 1 in 0s
no output directory oldname
```

## Output: 1b

```
== names2-path: N/dist/warden.exe build --driver C:\Users\jeff\buildwarden-loop\.scratch\r40\oldname\warden-driver-container.exe --dockerfile df/Dockerfile --output R/out/oldpath df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: driver defect: the driver "container" (C:\Users\jeff\buildwarden-loop\.scratch\r40\oldname\warden-driver-container.exe) exited 1 from describe
  The driver's last output:
    [warden] driver: this file is the driver finch, podman or docker, by its name, and it is named warden-driver-container.exe
      To fix: name it warden-driver-finch.exe, warden-driver-podman.exe or warden-driver-docker.exe
  This is a bug in the driver "container" (C:\Users\jeff\buildwarden-loop\.scratch\r40\oldname\warden-driver-container.exe); report it to whoever provides it
exit 1 in 0s
no output directory oldpath
```

## Output: 2-main

```
Fri Jan  1 15:43:49 UTC 2027
## host
== doctor: N/dist/warden.exe doctor --driver podman
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 177 to send (31 from the user's ROOT store, 146 from Windows' full list); 375 left out
container runtime: podman
build link: engine: sound (ssh://user@127.0.0.1:51273/run/user/1000/podman/podman.sock)
build link: build network: made by each build and checked before it starts
build link: build namespace: made by each build and checked before it starts
build link: build container: made by each build and checked before it starts
build link: relay namespace: made by each build and checked before it starts
ok
exit 0 in 1s
containers: [] networks: [podman ]
## relay 1
== c1-1: N/dist/warden.exe build --driver podman --dockerfile c1/Dockerfile --output R/out/c1-1 c1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: cpahtacu
[warden] Downloading relay 1.0.0-dev.2 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.2/
[warden] Building relay image: warden-relay-image:15917d44c49e5362adbc9b5ecdf899b63f1fce080cc4b7fad86b95a48449178c
[warden] Pulling image: public.ecr.aws/docker/library/alpine:3.20
Trying to pull public.ecr.aws/docker/library/alpine:3.20...
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
Executing busybox-1.36.1-r31.trigger
Executing ca-certificates-20261020-r0.trigger
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r40/out/c1-1)
exit 0 in 18s
== inspect-c1-1: N/dist/warden.exe inspect R/out/c1-1
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 0s
2027-01-01T15:43:58.413Z INFO relay 1.0.0-dev.2 started: mode container, claim address 0.0.0.0:8301, build interface eth0
  "name": "podman",
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden-driver-container\\round-container\\dist\\warden-driver-podman.exe",
  "sha256": "fb7b35640d5939067075ab51fcb28f4fef8422c6f4cdb83cde802aed9747bf43",
  "found": "beside-warden",
== c1-2: N/dist/warden.exe build --driver podman --dockerfile c1/Dockerfile --output R/out/c1-2 c1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: 0wzbjn82
[warden] Pulling image: public.ecr.aws/docker/library/alpine:3.20
Trying to pull public.ecr.aws/docker/library/alpine:3.20...
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
Executing busybox-1.36.1-r31.trigger
Executing ca-certificates-20261020-r0.trigger
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r40/out/c1-2)
exit 0 in 14s
== inspect-c1-2: N/dist/warden.exe inspect R/out/c1-2
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 0s
2027-01-01T15:44:12.834Z INFO relay 1.0.0-dev.2 started: mode container, claim address 0.0.0.0:8301, build interface eth0
containers: [] networks: [podman ]
== none-named: N/dist/warden.exe build --guest container:linux --dockerfile df/Dockerfile --output R/out/none-named df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: first that fits; guest: --guest)
[warden] input: df/Dockerfile (--dockerfile)
[warden] Build ID: t3xg1jfd
[warden] Pulling image: public.ecr.aws/docker/library/alpine:3.20
Trying to pull public.ecr.aws/docker/library/alpine:3.20...
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
small build ran
[warden] Executing build...
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r40/out/none-named)
exit 0 in 13s
  "name": "podman",
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden-driver-container\\round-container\\dist\\warden-driver-podman.exe",
  "sha256": "fb7b35640d5939067075ab51fcb28f4fef8422c6f4cdb83cde802aed9747bf43",
  "found": "beside-warden",
## input
== in-si: N/dist/warden.exe build --driver podman --script si/build.sh --image public.ecr.aws/docker/library/alpine:3.20 --output R/out/in-si si
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script si/build.sh in public.ecr.aws/docker/library/alpine:3.20 (--script, --image)
[warden] Build ID: hs0mpfyn
[warden] Pulling image: public.ecr.aws/docker/library/alpine:3.20
Trying to pull public.ecr.aws/docker/library/alpine:3.20...
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
script build ran in 3.20.10
[warden] Executing build...
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r40/out/in-si)
exit 0 in 13s
  "name": "podman",
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden-driver-container\\round-container\\dist\\warden-driver-podman.exe",
  "sha256": "fb7b35640d5939067075ab51fcb28f4fef8422c6f4cdb83cde802aed9747bf43",
  "found": "beside-warden",
== in-norelay: N/dist/warden.exe build --driver podman --dockerfile df/Dockerfile --output R/out/in-norelay df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile)
[warden] Build ID: bvqlhvss
[warden] Pulling relay image: localhost/r40-no-such-relay:v0
Trying to pull localhost/r40-no-such-relay:v0...
Error: unable to copy from source docker://localhost/r40-no-such-relay:v0: initializing source docker://localhost/r40-no-such-relay:v0: pinging container registry localhost: Get "https://localhost/v2/": dial tcp 127.0.0.1:443: connect: connection refused
[warden] Tearing down environment...
[warden] driver podman: the relay image: error pulling image localhost/r40-no-such-relay:v0: exit status 125
warden: build FAILED
[warden] ERROR: the relay image: error pulling image localhost/r40-no-such-relay:v0: exit status 125
  To fix: check that WARDEN_RELAY_IMAGE names an image the container runtime has or can pull
exit 1 in 5s
== in-unused: N/dist/warden.exe build --driver podman --dockerfile df/Dockerfile --output R/out/in-unused df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile; not used: WARDEN_IMAGE)
[warden] Build ID: 98vigi5h
[warden] Pulling image: public.ecr.aws/docker/library/alpine:3.20
Trying to pull public.ecr.aws/docker/library/alpine:3.20...
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
small build ran
[warden] Executing build...
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r40/out/in-unused)
exit 0 in 13s
2027-01-01T15:44:58.658Z INFO relay 1.0.0-dev.2 started: mode container, claim address 0.0.0.0:8301, build interface eth0
== in-sonly: N/dist/warden.exe build --driver podman --script si/build.sh --output R/out/in-sonly si
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] ERROR: si/build.sh (--script) needs an image to run in container:linux/amd64
  To fix: name one with it, as --image alpine:3.21
exit 1 in 0s
== in-ionly: N/dist/warden.exe build --driver podman --image public.ecr.aws/docker/library/alpine:3.20 --output R/out/in-ionly si
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] ERROR: --image names an image, and --script names no script to run in it
  To fix: give --script too, or drop --image
exit 1 in 0s
Dockerfile
build.sh
== in-none: N/dist/warden.exe build --driver podman --output R/out/in-none
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] ERROR: nothing names what to build in container:linux/amd64
  To fix: name a Containerfile with --dockerfile, WARDEN_DOCKERFILE, or dockerfile in [build], [build.guest.linux] or [build.driver.podman] of warden.toml; or a script and its image, as --script build.sh --image alpine:3.21
exit 1 in 0s
no output directory in-sonly
no output directory in-ionly
no output directory in-none
containers: [] networks: [podman ]
## relay 2 to 4
== r2a: N/dist/warden.exe build --driver podman --config R/r2a.toml --dockerfile c1/Dockerfile --output R/out/r2a c1
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r40\r2a.toml (--config)
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: 6ejjmz4k
[warden] Pulling image: public.ecr.aws/docker/library/alpine:3.20
Trying to pull public.ecr.aws/docker/library/alpine:3.20...
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
Executing busybox-1.36.1-r31.trigger
Executing ca-certificates-20261020-r0.trigger
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r40/out/r2a)
exit 0 in 13s
== inspect-r2a: N/dist/warden.exe inspect R/out/r2a
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 0s
2027-01-01T15:45:12.501Z INFO relay 1.0.0-dev.2 started: mode container, claim address 0.0.0.0:8301, build interface eth0
== r2b: N/dist/warden.exe build --driver podman --config R/r2b.toml --dockerfile c1/Dockerfile --output R/out/r2b c1
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r40\r2b.toml (--config)
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: ifld6k80
[warden] Pulling image: public.ecr.aws/docker/library/alpine:3.20
Trying to pull public.ecr.aws/docker/library/alpine:3.20...
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
Executing busybox-1.36.1-r31.trigger
Executing ca-certificates-20261020-r0.trigger
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r40/out/r2b)
exit 0 in 14s
== inspect-r2b: N/dist/warden.exe inspect R/out/r2b
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 0s
2027-01-01T15:45:26.053Z INFO relay 1.0.0-dev.2 started: mode container, claim address 0.0.0.0:8301, build interface eth0
== relimg: podman build -q -t localhost/r40-relay:v1 R/relimg
exit 0 in 1s
== r3a: N/dist/warden.exe build --driver podman --config R/r3a.toml --dockerfile c1/Dockerfile --output R/out/r3a c1
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r40\r3a.toml (--config)
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: u6y6vjv6
[warden] Using relay image: localhost/r40-relay:v1
[warden] Pulling image: public.ecr.aws/docker/library/alpine:3.20
Trying to pull public.ecr.aws/docker/library/alpine:3.20...
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
Executing busybox-1.36.1-r31.trigger
Executing ca-certificates-20261020-r0.trigger
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r40/out/r3a)
exit 0 in 13s
== inspect-r3a: N/dist/warden.exe inspect R/out/r3a
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 0s
2027-01-01T15:45:40.449Z INFO relay 1.0.0-dev.2 started: mode container, claim address 0.0.0.0:8301, build interface eth0
== r3b: N/dist/warden.exe build --driver podman --config R/r3b.toml --dockerfile df/Dockerfile --output R/out/r3b df
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r40\r3b.toml (--config)
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile)
[warden] Build ID: w5qgesr4
[warden] Pulling relay image: localhost/r40-no-such-relay:v0
Trying to pull localhost/r40-no-such-relay:v0...
Error: unable to copy from source docker://localhost/r40-no-such-relay:v0: initializing source docker://localhost/r40-no-such-relay:v0: pinging container registry localhost: Get "https://localhost/v2/": dial tcp 127.0.0.1:443: connect: connection refused
[warden] Tearing down environment...
[warden] driver podman: the relay image: error pulling image localhost/r40-no-such-relay:v0: exit status 125
warden: build FAILED
[warden] ERROR: the relay image: error pulling image localhost/r40-no-such-relay:v0: exit status 125
  To fix: check that [driver.podman] relay_image in C:\Users\jeff\buildwarden-loop\.scratch\r40\r3b.toml names an image the container runtime has or can pull
exit 1 in 5s
== r3c: N/dist/warden.exe build --driver podman --config R/r3c.toml --dockerfile df/Dockerfile --output R/out/r3c df
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r40\r3c.toml (--config)
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile)
[warden] Build ID: on9q6mem
[warden] Using relay image: public.ecr.aws/docker/library/alpine:3.20
[warden] Pulling image: public.ecr.aws/docker/library/alpine:3.20
Trying to pull public.ecr.aws/docker/library/alpine:3.20...
[warden] Allocating network...
[warden] Starting relay...
[warden] Tearing down environment...
[warden] driver podman: the relay (public.ecr.aws/docker/library/alpine:3.20) cannot be run: Error: crun: executable file `--mode=container` not found in $PATH: No such file or directory: OCI runtime attempted to invoke a command that was not found
warden: build FAILED
[warden] ERROR: the relay (public.ecr.aws/docker/library/alpine:3.20) cannot be run: Error: crun: executable file `--mode=container` not found in $PATH: No such file or directory: OCI runtime attempted to invoke a command that was not found
  To fix: check that [driver.podman] relay_image in C:\Users\jeff\buildwarden-loop\.scratch\r40\r3c.toml names a relay for this machine, or an image whose entry point is one
exit 1 in 8s
== r3c-run: podman run --rm public.ecr.aws/docker/library/alpine:3.20 --mode=container --claim-addr=0.0.0.0:8301 --build-if=eth0
Error: preparing container 084065f07744a5cb946516d9061827837d7a4c6517e92feba5bc0c386c1a7d73 for attach: crun: executable file `--mode=container` not found in $PATH: No such file or directory: OCI runtime attempted to invoke a command that was not found
exit 127 in 0s
== r4a: N/dist/warden.exe build --driver podman --config R/r4a.toml --dockerfile df/Dockerfile --output R/out/r4a df
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r40\r4a.toml (--config)
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile)
[warden] driver podman: [driver.podman] relay_image in C:\Users\jeff\buildwarden-loop\.scratch\r40\r4a.toml and [driver.podman] relay_source in C:\Users\jeff\buildwarden-loop\.scratch\r40\r4a.toml are both set: a named relay image is not taken from a release
[warden] ERROR: [driver.podman] relay_image in C:\Users\jeff\buildwarden-loop\.scratch\r40\r4a.toml and [driver.podman] relay_source in C:\Users\jeff\buildwarden-loop\.scratch\r40\r4a.toml are both set: a named relay image is not taken from a release
  To fix: remove one of them; to keep relay_source for other drivers, set it under their own [driver.<name>] tables
exit 1 in 0s
== r4b: N/dist/warden.exe build --driver podman --config R/r4b.toml --dockerfile df/Dockerfile --output R/out/r4b df
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r40\r4b.toml (--config)
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile)
[warden] driver podman: [driver.podman] relay_image in C:\Users\jeff\buildwarden-loop\.scratch\r40\r4b.toml is "dev": the driver no longer builds a relay from source
[warden] ERROR: [driver.podman] relay_image in C:\Users\jeff\buildwarden-loop\.scratch\r40\r4b.toml is "dev": the driver no longer builds a relay from source
  To fix: remove it to use the released relay, or set relay_source to a relay binary you built
exit 1 in 1s
no output directory r4a
no output directory r4b
containers: [] networks: [podman ]
Fri Jan  1 15:46:03 UTC 2027
```

## Output: containers made by 2-main

```
      1 localhost/r40-relay:v1
      8 localhost/warden-holder:1d208b1503d7afdd
     40 localhost/warden-netns:664961c598f3dc34
      7 localhost/warden-relay-image:15917d44c49e5362adbc9b5ecdf899b63f1fce080cc4b7fad86b95a48449178c
     10 public.ecr.aws/docker/library/alpine:3.20
```

## Output: 3-onefile

```
holder localhost/warden-holder:1d208b1503d7afdd netns localhost/warden-netns:664961c598f3dc34
build 1: 0
build 4: 0
## 1
which: no go in (/c/Users/jeff/buildwarden-loop/.scratch/r40/one/alone:/c/Program Files/RedHat/Podman:/c/WINDOWS/system32:/c/WINDOWS:/c/WINDOWS/System32/WindowsPowerShell/v1.0:/usr/bin:/bin)
no go on PATH
== of1-list: R/one/w/warden.exe driver list
podman         dev      C:\Users\jeff\buildwarden-loop\.scratch\r40\one\alone\warden-driver-podman.exe  PATH
exit 0 in 1s
== of1-doctor: R/one/w/warden.exe doctor --driver podman
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 177 to send (31 from the user's ROOT store, 146 from Windows' full list); 375 left out
container runtime: podman
build link: engine: sound (ssh://user@127.0.0.1:51273/run/user/1000/podman/podman.sock)
build link: build network: made by each build and checked before it starts
build link: build namespace: made by each build and checked before it starts
build link: build container: made by each build and checked before it starts
build link: relay namespace: made by each build and checked before it starts
ok
exit 0 in 0s
== of1: R/one/w/warden.exe build --driver podman --dockerfile c1/Dockerfile --output R/out/of1 c1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: mdhpnoxc
[warden] Pulling image: public.ecr.aws/docker/library/alpine:3.20
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r40/out/of1)
exit 0 in 12s
== of1-inspect: R/one/w/warden.exe inspect R/out/of1
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 0s
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r40\\one\\alone\\warden-driver-podman.exe",
  "found": "PATH",
no image built
in alone: warden-driver-podman.exe
containers: [] networks: [podman ]
## 2
which: no go in (/c/Users/jeff/buildwarden-loop/.scratch/r40/one/junk:/c/Program Files/RedHat/Podman:/c/WINDOWS/system32:/c/WINDOWS:/c/WINDOWS/System32/WindowsPowerShell/v1.0:/usr/bin:/bin)
no go on PATH
== of2-list: R/one/w/warden.exe driver list
podman         dev      C:\Users\jeff\buildwarden-loop\.scratch\r40\one\junk\warden-driver-podman.exe  PATH
exit 0 in 1s
== of2-doctor: R/one/w/warden.exe doctor --driver podman
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 177 to send (31 from the user's ROOT store, 146 from Windows' full list); 375 left out
container runtime: podman
build link: engine: sound (ssh://user@127.0.0.1:51273/run/user/1000/podman/podman.sock)
build link: build network: made by each build and checked before it starts
build link: build namespace: made by each build and checked before it starts
build link: build container: made by each build and checked before it starts
build link: relay namespace: made by each build and checked before it starts
ok
exit 0 in 0s
== of2: R/one/w/warden.exe build --driver podman --dockerfile c1/Dockerfile --output R/out/of2 c1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: 7d9ptzey
[warden] Pulling image: public.ecr.aws/docker/library/alpine:3.20
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r40/out/of2)
exit 0 in 11s
== of2-inspect: R/one/w/warden.exe inspect R/out/of2
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 0s
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r40\\one\\junk\\warden-driver-podman.exe",
  "found": "PATH",
no image built
in junk: warden-driver-podman.exe warden-io
containers: [] networks: [podman ]
## 3
which: no go in (/c/Users/jeff/buildwarden-loop/.scratch/r40/one/distcopy:/c/Program Files/RedHat/Podman:/c/WINDOWS/system32:/c/WINDOWS:/c/WINDOWS/System32/WindowsPowerShell/v1.0:/usr/bin:/bin)
no go on PATH
== of3-list: R/one/w/warden.exe driver list
podman         dev      C:\Users\jeff\buildwarden-loop\.scratch\r40\one\distcopy\warden-driver-podman.exe  PATH
exit 0 in 0s
== of3-doctor: R/one/w/warden.exe doctor --driver podman
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 177 to send (31 from the user's ROOT store, 146 from Windows' full list); 375 left out
container runtime: podman
build link: engine: sound (ssh://user@127.0.0.1:51273/run/user/1000/podman/podman.sock)
build link: build network: made by each build and checked before it starts
build link: build namespace: made by each build and checked before it starts
build link: build container: made by each build and checked before it starts
build link: relay namespace: made by each build and checked before it starts
ok
exit 0 in 1s
== of3: R/one/w/warden.exe build --driver podman --dockerfile c1/Dockerfile --output R/out/of3 c1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: pgmm34o9
[warden] Tearing down environment...
[warden] driver podman: holder image: building ./cmd/warden-pause from source: C:\Users\jeff\buildwarden-loop\.scratch\r40\one\distcopy\warden-driver-podman.exe (version dev) is not inside a buildwarden-driver-container source tree
warden: build FAILED
[warden] ERROR: holder image: building ./cmd/warden-pause from source: C:\Users\jeff\buildwarden-loop\.scratch\r40\one\distcopy\warden-driver-podman.exe (version dev) is not inside a buildwarden-driver-container source tree
  To fix: run 'make build' in the container driver's source tree (buildwarden/buildwarden-driver-container) and use a driver of its dist
exit 1 in 0s
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r40\\one\\distcopy\\warden-driver-podman.exe",
  "found": "PATH",
no image built
in distcopy: warden-driver-podman.exe
containers: [] networks: [podman ]
## 4
which: no go in (/c/Users/jeff/buildwarden-loop/.scratch/r40/one/plain:/c/Program Files/RedHat/Podman:/c/WINDOWS/system32:/c/WINDOWS:/c/WINDOWS/System32/WindowsPowerShell/v1.0:/usr/bin:/bin)
no go on PATH
== of4-list: R/one/w/warden.exe driver list
podman         dev      C:\Users\jeff\buildwarden-loop\.scratch\r40\one\plain\warden-driver-podman.exe  PATH
exit 0 in 0s
== of4-doctor: R/one/w/warden.exe doctor --driver podman
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 177 to send (31 from the user's ROOT store, 146 from Windows' full list); 375 left out
[warden] driver podman: this container driver was built without its guest files
[warden] ERROR: this container driver was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-container, which embeds them
exit 1 in 0s
== of4: R/one/w/warden.exe build --driver podman --dockerfile c1/Dockerfile --output R/out/of4 c1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] driver podman: this container driver was built without its guest files
[warden] ERROR: this container driver was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-container, which embeds them
exit 1 in 0s
grep: /c/Users/jeff/buildwarden-loop/.scratch/r40/out/of4/driver.json: No such file or directory
no image built
in plain: warden-driver-podman.exe
containers: [] networks: [podman ]
```

## Output: 3b-release

```
## 1
== check-finch: go tool driver-release check dist/release/registry-entry-finch-windows-amd64.json dist/release/warden-driver-container-windows-amd64.exe
dist/release/registry-entry-finch-windows-amd64.json: ok, the digest, the platform and the statement; describe was run
exit 0 in 2s
== check-podman: go tool driver-release check dist/release/registry-entry-podman-windows-amd64.json dist/release/warden-driver-container-windows-amd64.exe
dist/release/registry-entry-podman-windows-amd64.json: ok, the digest, the platform and the statement; describe was run
exit 0 in 0s
== check-docker: go tool driver-release check dist/release/registry-entry-docker-windows-amd64.json dist/release/warden-driver-container-windows-amd64.exe
dist/release/registry-entry-docker-windows-amd64.json: ok, the digest, the platform and the statement; describe was run
exit 0 in 1s
## 2
== rel-static: make driver-conformance DRIVER=R/rel/alone/warden-driver-podman.exe DRIVER_CONFORMANCE_FLAGS=--tier static
go build -o dist/driver-conformance.exe \
	github.com/buildwarden/buildwarden/conformance/driver/cmd/driver-conformance
dist/driver-conformance.exe --driver C:/Users/jeff/buildwarden-loop/.scratch/r40/rel/alone/warden-driver-podman.exe --tier static
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
skip static: images by name (DRV-87): the driver lists no images
ok   static: relay shapes (DRV-71)
skip static: relay VM keys together (DRV-72): the driver lists neither key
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
exit 0 in 5s
## 3
== rel-list: N/dist/warden.exe driver list
NAME           VERSION       RUNS                                                                                                                                                      FOUND
finch          dev           C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\round-container\dist\warden-driver-finch.exe                             beside warden
podman         0.0.0-dryrun  C:\Users\jeff\buildwarden-loop\.scratch\r40\rel\alone\warden-driver-podman.exe                                                                            PATH
                               shadows C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\round-container\dist\warden-driver-podman.exe (beside warden)
docker         dev           C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\round-container\dist\warden-driver-docker.exe                            beside warden
qemu           -             -                                                                                                                                                         not found
vz             -             -                                                                                                                                                         not found
hyperv         -             -                                                                                                                                                         not found
firecracker    -             -                                                                                                                                                         not found
warden driver install puts drivers in C:\Users\jeff\AppData\Local\warden\drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0 in 0s
== rel-doctor: N/dist/warden.exe doctor --driver podman
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 177 to send (31 from the user's ROOT store, 146 from Windows' full list); 375 left out
container runtime: podman
build link: engine: sound (ssh://user@127.0.0.1:51273/run/user/1000/podman/podman.sock)
build link: build network: made by each build and checked before it starts
build link: build namespace: made by each build and checked before it starts
build link: build container: made by each build and checked before it starts
build link: relay namespace: made by each build and checked before it starts
ok
exit 0 in 1s
== rel-build: N/dist/warden.exe build --driver podman --dockerfile df/Dockerfile --output R/out/rel-build df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile)
[warden] Build ID: q3kbsdhe
Trying to pull ghcr.io/buildwarden/holder@sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a609aa6304c...
Error: unable to copy from source docker://ghcr.io/buildwarden/holder@sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a609aa6304c: initializing source docker://ghcr.io/buildwarden/holder@sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a609aa6304c: reading manifest sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a609aa6304c in ghcr.io/buildwarden/holder: manifest unknown
[warden] Tearing down environment...
[warden] driver podman: holder image: pulling ghcr.io/buildwarden/holder@sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a609aa6304c: exit status 125
warden: build FAILED
[warden] ERROR: driver "podman" (C:\Users\jeff\buildwarden-loop\.scratch\r40\rel\alone\warden-driver-podman.exe): holder image: pulling ghcr.io/buildwarden/holder@sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a609aa6304c: exit status 125
  The driver's last output:
    [warden] Build ID: q3kbsdhe
    Trying to pull ghcr.io/buildwarden/holder@sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a609aa6304c...
    Error: unable to copy from source docker://ghcr.io/buildwarden/holder@sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a609aa6304c: initializing source docker://ghcr.io/buildwarden/holder@sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a609aa6304c: reading manifest sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a609aa6304c in ghcr.io/buildwarden/holder: manifest unknown
    [warden] Tearing down environment...
    [warden] driver podman: holder image: pulling ghcr.io/buildwarden/holder@sha256:72864ff3aa50f800ca5bc866483ccc8d66bea1f9ab9776b810453a609aa6304c: exit status 125
  This is a bug in the driver "podman" (C:\Users\jeff\buildwarden-loop\.scratch\r40\rel\alone\warden-driver-podman.exe) version 0.0.0-dryrun; report it at https://github.com/buildwarden/buildwarden-driver-container/issues/new
exit 1 in 1s
  "version": "0.0.0-dryrun",
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r40\\rel\\alone\\warden-driver-podman.exe",
  "sha256": "d09699a9e5036f42c75c3a4cf4d6c944ba257fd141978bbddda910e20319558f",
  "found": "PATH",
      "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden-driver-container\\round-container\\dist\\warden-driver-podman.exe",
      "found": "beside-warden"
no image built or pulled
containers: [] networks: [podman ]
## 4
published holder here before: exit 1 (1 is no)
no ghcr.io image
== native-make: make build VERSION=0.0.0-native HOLDER_IMAGE=ghcr.io/buildwarden/holder@sha256:c0abf7ad061cc7f010650ac3dd39f0abc1e075b595ed6086f5e1f5de294245d3 NETNS_IMAGE=localhost/warden-netns:664961c598f3dc34
rm -f internal/container/guestfiles/warden-io-linux
GOOS=linux CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" \
	-o internal/container/guestfiles/warden-io-linux github.com/buildwarden/buildwarden/cmd/warden-io
mkdir -p dist
rm -f dist/warden-driver-container.exe dist/warden-driver-finch.exe dist/warden-driver-podman.exe dist/warden-driver-docker.exe
CGO_ENABLED=0 go build -tags guestfiles -trimpath -ldflags "-X github.com/buildwarden/buildwarden-driver-container/internal/container.Version=0.0.0-native -X github.com/buildwarden/buildwarden-driver-container/internal/container.holderImageRef=ghcr.io/buildwarden/holder@sha256:c0abf7ad061cc7f010650ac3dd39f0abc1e075b595ed6086f5e1f5de294245d3 -X github.com/buildwarden/buildwarden-driver-container/internal/container.netnsImageRef=localhost/warden-netns:664961c598f3dc34" \
	-o dist/warden-driver-finch.exe ./cmd/warden-driver-container
cp dist/warden-driver-finch.exe dist/warden-driver-podman.exe
cp dist/warden-driver-finch.exe dist/warden-driver-docker.exe
exit 0 in 1s
== native-1: N/dist/warden.exe build --driver podman --dockerfile c1/Dockerfile --output R/out/native-1 c1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: mfrc2swh
Trying to pull ghcr.io/buildwarden/holder@sha256:c0abf7ad061cc7f010650ac3dd39f0abc1e075b595ed6086f5e1f5de294245d3...
[warden] Pulling image: public.ecr.aws/docker/library/alpine:3.20
Trying to pull public.ecr.aws/docker/library/alpine:3.20...
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
Executing busybox-1.36.1-r31.trigger
Executing ca-certificates-20261020-r0.trigger
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r40/out/native-1)
exit 0 in 15s
== native-1-inspect: N/dist/warden.exe inspect R/out/native-1
════════════════════════════════════════════════════════════════════════════════
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  oci-image/v1  payload verified
    public.ecr.aws/docker/library/alpine:3.20 sha256:c64c687cbea9300178b30c95835354e34c4e4febc4badfe27102879de0483b5e (not the payload's own hash: the runtime re-serialized the manifest, or the digest names an index)
════════════════════════════════════════════════════════════════════════════════
✅ ENVIRONMENT public.ecr.aws/docker/library/alpine:3.20 (13064 bytes)
✅ GET /bootstrap (42 bytes)
✅ GET /build-script (192 bytes)
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /example.html (577 bytes)
════════════════════════════════════════════════════════════════════════════════
  SUMMARY: 65 records, 18 requests, 4.5 MB audited, 1 artifact(s)
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
════════════════════════════════════════════════════════════════════════════════
exit 0 in 0s
  "version": "0.0.0-native",
  "sha256": "c36c8b3b50bd5ce5e0f5387b14ddf8beaf74311a4de77a9c9f2c7c968b6c91fd",
11a12
> sha256:3deef90cca6c8cb31a71ba2fa0dd01c2779978b647cab53b9f2dae5543c46fd5 ghcr.io/buildwarden/holder:<none>
== native-2: N/dist/warden.exe build --driver podman --dockerfile c1/Dockerfile --output R/out/native-2 c1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: 666ec103
[warden] Pulling image: public.ecr.aws/docker/library/alpine:3.20
Trying to pull public.ecr.aws/docker/library/alpine:3.20...
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
Executing busybox-1.36.1-r31.trigger
Executing ca-certificates-20261020-r0.trigger
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r40/out/native-2)
exit 0 in 13s
== native-2-inspect: N/dist/warden.exe inspect R/out/native-2
════════════════════════════════════════════════════════════════════════════════
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  oci-image/v1  payload verified
    public.ecr.aws/docker/library/alpine:3.20 sha256:c64c687cbea9300178b30c95835354e34c4e4febc4badfe27102879de0483b5e (not the payload's own hash: the runtime re-serialized the manifest, or the digest names an index)
════════════════════════════════════════════════════════════════════════════════
✅ ENVIRONMENT public.ecr.aws/docker/library/alpine:3.20 (13064 bytes)
✅ GET /bootstrap (42 bytes)
✅ GET /build-script (192 bytes)
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
✅ ARTIFACT POST /example.html (577 bytes)
════════════════════════════════════════════════════════════════════════════════
  SUMMARY: 65 records, 18 requests, 4.5 MB audited, 1 artifact(s)
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
════════════════════════════════════════════════════════════════════════════════
exit 0 in 0s
  "version": "0.0.0-native",
  "sha256": "c36c8b3b50bd5ce5e0f5387b14ddf8beaf74311a4de77a9c9f2c7c968b6c91fd",
no image added by build 2
published holder here after: exit 0
ghcr.io/buildwarden/holder            <none>                                                            sha256:c0abf7ad061cc7f010650ac3dd39f0abc1e075b595ed6086f5e1f5de294245d3  3deef90cca6c  4 days ago     1.34 MB
containers: [] networks: [podman ]
== dev-again: make build
rm -f internal/container/guestfiles/warden-io-linux
GOOS=linux CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" \
	-o internal/container/guestfiles/warden-io-linux github.com/buildwarden/buildwarden/cmd/warden-io
mkdir -p dist
rm -f dist/warden-driver-container.exe dist/warden-driver-finch.exe dist/warden-driver-podman.exe dist/warden-driver-docker.exe
CGO_ENABLED=0 go build -tags guestfiles -trimpath  \
	-o dist/warden-driver-finch.exe ./cmd/warden-driver-container
cp dist/warden-driver-finch.exe dist/warden-driver-podman.exe
cp dist/warden-driver-finch.exe dist/warden-driver-docker.exe
exit 0 in 1s
== dev-list: N/dist/warden.exe driver list
NAME           VERSION  RUNS                                                                                                                            FOUND
finch          dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\round-container\dist\warden-driver-finch.exe   beside warden
podman         dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\round-container\dist\warden-driver-podman.exe  beside warden
docker         dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\round-container\dist\warden-driver-docker.exe  beside warden
qemu           -        -                                                                                                                               not found
vz             -        -                                                                                                                               not found
hyperv         -        -                                                                                                                               not found
firecracker    -        -                                                                                                                               not found
warden driver install puts drivers in C:\Users\jeff\AppData\Local\warden\drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0 in 0s
```

## Output: 4-int

```
== int-new-ctrlc
helper exit 0
GenerateConsoleCtrlEvent(CTRL_C_EVENT): 1 The operation completed successfully.
warden exit code 130 after 2.491s (exit status 130); started 16s before the action
driver 77532 alive 15s after warden exit: false
Interrupted, cleaning up... (press ctrl+c again to force)
warden: build interrupted
containers: [] networks: [podman ]
== int-new-kill-driver
helper exit 0
TerminateProcess driver 74456 <nil>
warden exit code 1 after 2.5s (exit status 1); started 17s before the action
driver 74456 alive 15s after warden exit: false
warden: build FAILED
[warden] ERROR: driver defect: the driver "podman" (C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\round-container\dist\warden-driver-podman.exe) ended with neither stopped nor failed
containers: [] networks: [podman ]
== int-new-kill-warden
helper exit 0
TerminateProcess warden 74888 <nil>
warden exit code 1 after 4ms (exit status 1); started 16s before the action
driver 57924 alive 15s after warden exit: false
containers: [] networks: [podman ]
== clean-new: N/dist/warden.exe clean --driver podman
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Cleaning up after build m72gm0ww (podman)
Kept the cache (17335 MB, C:\Users\jeff\AppData\Local\warden); --cache removes it
Removed 1 resource(s).
exit 0 in 1s
containers: [] networks: [podman ]
```

## Output: 6-https

```
FROM public.ecr.aws/docker/library/debian:bookworm-slim
RUN apt-get update -q && apt-get install -qy --no-install-recommends curl && curl -fsS https://example.com/ -o /tmp/p.html && grep -o "<title>.*</title>" /tmp/p.html
== deb: N/dist/warden.exe build --driver podman --dockerfile deb/Dockerfile --output R/out/deb deb
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: deb/Dockerfile (--dockerfile)
[warden] Build ID: wyyhvh3u
[warden] Pulling image: public.ecr.aws/docker/library/debian:bookworm-slim
Trying to pull public.ecr.aws/docker/library/debian:bookworm-slim...
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
Fetched 9433 kB in 1s (9996 kB/s)
Reading package lists...
Reading package lists...
Building dependency tree...
Reading state information...
The following additional packages will be installed:
  libbrotli1 libcurl4 libgssapi-krb5-2 libk5crypto3 libkeyutils1 libkrb5-3
  libkrb5support0 libldap-2.5-0 libnghttp2-14 libpsl5 librtmp1 libsasl2-2
  libsasl2-modules-db libssh2-1 libssl3
Suggested packages:
  krb5-doc krb5-user
Recommended packages:
  ca-certificates krb5-locales libldap-common publicsuffix libsasl2-modules
The following NEW packages will be installed:
  curl libbrotli1 libcurl4 libgssapi-krb5-2 libk5crypto3 libkeyutils1
  libkrb5-3 libkrb5support0 libldap-2.5-0 libnghttp2-14 libpsl5 librtmp1
  libsasl2-2 libsasl2-modules-db libssh2-1 libssl3
0 upgraded, 16 newly installed, 0 to remove and 0 not upgraded.
Need to get 4243 kB of archives.
After this operation, 12.0 MB of additional disk space will be used.
debconf: delaying package configuration, since apt-utils is not installed
Fetched 4243 kB in 0s (31.7 MB/s)
Processing triggers for libc-bin (2.36-9+deb12u15) ...
<title>Example Domain</title>
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r40/out/deb)
exit 0 in 17s
== deb-inspect: N/dist/warden.exe inspect R/out/deb
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 99 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 1s
2027-01-01T15:49:09.561Z INFO relay 1.0.0-dev.2 started: mode container, claim address 0.0.0.0:8301, build interface eth0
FROM public.ecr.aws/docker/library/rockylinux:9
RUN cat /etc/redhat-release && curl -fsS https://example.com/ -o /tmp/p.html && grep -o "<title>.*</title>" /tmp/p.html
== rh: N/dist/warden.exe build --driver podman --dockerfile rh/Dockerfile --output R/out/rh rh
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: rh/Dockerfile (--dockerfile)
[warden] Build ID: jbaly663
[warden] Pulling image: public.ecr.aws/docker/library/rockylinux:9
Trying to pull public.ecr.aws/docker/library/rockylinux:9...
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
Rocky Linux release 9.9 (Blue Onyx)
[warden] Executing build...
<title>Example Domain</title>
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r40/out/rh)
exit 0 in 15s
== rh-inspect: N/dist/warden.exe inspect R/out/rh
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 0s
2027-01-01T15:49:28.674Z INFO relay 1.0.0-dev.2 started: mode container, claim address 0.0.0.0:8301, build interface eth0
containers: [] networks: [podman ]
```

## Output: 5-conf-podman

```
$ make driver-conformance RUNTIME=podman DRIVER_CONFORMANCE_FLAGS=--base-image public.ecr.aws/docker/library/alpine:3.20 --skip shell
Fri Jan  1 15:49:38 UTC 2027
go build -o dist/driver-conformance.exe \
	github.com/buildwarden/buildwarden/conformance/driver/cmd/driver-conformance
dist/driver-conformance.exe --driver dist/warden-driver-podman.exe --base-image public.ecr.aws/docker/library/alpine:3.20 --skip shell
run: qualification; guests linux
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
skip static: images by name (DRV-87): the driver lists no images
ok   static: relay shapes (DRV-71)
skip static: relay VM keys together (DRV-72): the driver lists neither key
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
ok   lifecycle[linux]: probe (DRV-30, DRV-32, DRV-33, DRV-84)
ok   lifecycle[linux]: sequence (DRV-16, DRV-20, DRV-39, DRV-42, DRV-44, DRV-45, DRV-46, DRV-47, DRV-49)
ok   lifecycle[linux]: success (DRV-14, DRV-15, DRV-43, DRV-45)
ok   lifecycle[linux]: inputs (DRV-45)
ok   lifecycle[linux]: failure (DRV-45)
ok   lifecycle[linux]: stop (DRV-24, DRV-49)
ok   lifecycle[linux]: end of input (DRV-50, DRV-51)
ok   lifecycle[linux]: orphaned (DRV-51)
ok   lifecycle[linux]: kill (DRV-24, DRV-61, DRV-C10)
ok   lifecycle[linux]: reap (DRV-24)
ok   lifecycle[linux]: diagnostics (DRV-45, DRV-92)
ok   lifecycle[linux]: two at once (DRV-45)
ok   lifecycle[linux]: clean (DRV-27, DRV-55, DRV-58)
skip lifecycle[linux]: keep (DRV-24, DRV-49): capabilities.keep is none
skip lifecycle[linux]: shell (DRV-28, DRV-53, DRV-65, DRV-66): skipped with --skip
ok   lifecycle[linux]: exited (DRV-48)
ok   lifecycle[linux]: doctor (DRV-25)
guest linux: pass (skipped with --skip: shell)
exit 0
Fri Jan  1 15:54:17 UTC 2027
containers: [] networks: [podman ]
```

## Output: 5-build-link

```
$ make build-link RUNTIME=podman
Fri Jan  1 15:54:17 UTC 2027
rm -f internal/container/guestfiles/warden-io-linux
GOOS=linux CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" \
	-o internal/container/guestfiles/warden-io-linux github.com/buildwarden/buildwarden/cmd/warden-io
mkdir -p dist
rm -f dist/warden-driver-container.exe dist/warden-driver-finch.exe dist/warden-driver-podman.exe dist/warden-driver-docker.exe
CGO_ENABLED=0 go build -tags guestfiles -trimpath  \
	-o dist/warden-driver-finch.exe ./cmd/warden-driver-container
cp dist/warden-driver-finch.exe dist/warden-driver-podman.exe
cp dist/warden-driver-finch.exe dist/warden-driver-docker.exe
CGO_ENABLED=0 go build -o dist/warden.exe github.com/buildwarden/buildwarden/cmd/warden
go build -o dist/build-link-cases.exe ./tools/build-link
dist/build-link-cases.exe -runtime "podman" -out "" \
	-images "public.ecr.aws/docker/library"
doctor warden doctor reports each part : pass
1 the relay answers, in build mode : pass
1s the relay answers, in shell mode : not run (no script(1) here; expected on windows)
2 nothing else answers, in build mode : pass
2s nothing else answers, in shell mode : not run (no script(1) here; expected on windows)
3 nothing of an earlier build is visible : pass
4-network-ipv6 a broken build network refuses the build : pass
4-network-member a broken build network refuses the build : pass
4-build-namespace-rule a broken build namespace refuses the build : pass
4-build-namespace-ipv6 a broken build namespace refuses the build : pass
4-resolver-rules a broken build namespace refuses the build : pass
4-relay-namespace-rule a broken relay namespace refuses the build : pass
4-relay-namespace-hook-rule a broken relay namespace refuses the build : pass
4-relay-namespace-ipv6 a broken relay namespace refuses the build : pass
4-net-raw a broken build container refuses the build : pass
4-host-mount a broken build container refuses the build : pass
4-engine a remote engine refuses the build and blocks doctor : pass
evidence: dist\build-link\20270101T155420Z
exit 0
Fri Jan  1 16:00:07 UTC 2027
containers: [] networks: [podman ]
```

## Output: make test

```
go test ./...
ok  	github.com/buildwarden/buildwarden-driver-container/cmd/warden-driver-container	11.439s
?   	github.com/buildwarden/buildwarden-driver-container/cmd/warden-pause	[no test files]
ok  	github.com/buildwarden/buildwarden-driver-container/internal/container	19.039s
ok  	github.com/buildwarden/buildwarden-driver-container/internal/container/guestfiles	0.355s
ok  	github.com/buildwarden/buildwarden-driver-container/tools/build-link	0.732s
ok  	github.com/buildwarden/buildwarden-driver-container/tools/statement	0.677s
```
