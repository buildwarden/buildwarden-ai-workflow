# container-release: validate/container-any at driver-container 57d68c2bbcb2: pass

Session `windows-desktop.attended-20261228T170931Z`, 2026-12-28 17:09 to 18:00Z, unattended, not elevated. Machine windows-desktop (x86_64, Windows 11
Pro 10.0.26300, Git Bash). Worktrees detached and clean: buildwarden-driver-container
57d68c2bbcb27ab5067ff44caca850b5706efea5 (PR 13), and buildwarden at its kit pin,
66397fb5daac0421b2b40d9a3ffb9330f85cebdf, for the old copy. Release files: artifact `release` of dry run 52340839162,
at the same head.

**Runtime: podman only** (client 5.8.3, server 5.8.9, rootless, in its WSL machine). No docker here, and finch is not
covered on Windows. No `WARDEN_*` variable was set, and no other `warden-driver-*` was on `PATH`.

## Result: every case AGENTS.md asks of podman passes

- **Set-up**: `make build`, `make warden`, `make test`: exit 0.
- **A release's file**, `warden-driver-container-windows-amd64.exe`:
  1. `driver-release check` passes for the entries of finch, podman and docker, each `describe was run`.
  2. Alone in a directory as `warden-driver-podman.exe`, `--tier static`: exit 0.
  3. First on `PATH`: `driver list` shows it, `0.0.0-dryrun`; `doctor --driver podman` ends `ok`. The build fails as it
     pulls `ghcr.io/buildwarden/holder@sha256:2fe6574c...`. No image built or pulled, no container or network left.
  4. `make build VERSION=0.0.0-native` with the published holder, which was not here before: the build pulls it and
     passes with `inspect`; the second pulls no helper image and passes. Then `make build` again.
- **Host, names 1 to 4, relay 1 to 4, input 1 to 4, one file 1 to 4, interruptions (Ctrl-C 130, driver killed 1, warden
  killed), the old copy's cases**: as AGENTS.md has them. Podman was stopped at the start, for names 4.
- **`make driver-conformance RUNTIME=podman`**, with AGENTS.md's flags: exit 0.
- **`make build-link RUNTIME=podman`**: exit 0; shell mode's two cases are not run on Windows by their nature.

**One extra run failed: the driver suite on the old copy**, which AGENTS.md does not ask for, exit 2. Its first five
lifecycle cases passed, then eight stopped at `Trying to pull docker.io/library/alpine:3.20` until the suite's one
minute was over. Cause: Docker Hub's limit of 100 anonymous pulls an hour. Right after, Docker Hub answered 429 with
`ratelimit-remaining: 0;w=3600`, and podman's debug log of the same pull says `toomanyrequests` (below). The same suite on
the same commit of the old copy passed on this machine at 07:16Z (evidence of container-micro-drivers at
d171420c1d6d). It was not run again.

Not run: docker (absent).

## Does podman ask ghcr.io again on the second build? No

Asked by the coordinator, as finch does. The second build of case 4 prints no `Trying to pull ghcr.io`. Its driver
finds the image with `image inspect` (`internal/container/images.go:65`). For the holder's start,
`podman --log-level=debug create <the same reference>` in podman's machine logged no request to a registry, while the
same log of `podman pull` has five `GET https://ghcr.io/...`. (`podman events` has a `pull` at each container's start, for
`localhost/` images too, so it does not tell.) Checked with `create`, not with the driver's own `run` line.

## Notes

1. **Docker Hub's limit.** Each build pulls its base image by tag, which asks Docker Hub even when the image is here.
   This round made 132 such pulls in 38 minutes. A round has to spread its suites over more than an hour, or sign in.
   At the limit podman tries again silently, so the user sees `Trying to pull ...` and nothing else for over a minute.
2. **Case 3's message** ends with `This is a bug in the driver "podman" ... report it`, for a pull that failed.
3. **Relay 1's start.** The cached relay file was moved aside and the untagged relay image of the last round removed, so
   that the first build downloads the relay. The relay it fetched has the same bytes as the one set aside.

## The machine at the end

Podman's machine is stopped again, as found. The images this round added are removed, and `image ls` is as it was after
the last round's relay image was removed. The user's own images and the volume `wslkernel-src` were not touched.

## lib.sh

```sh
L=/c/Users/jeff/buildwarden-loop; O=$L/.scratch/r31; OW=$(cygpath -m $O)
N=$L/.scratch/buildwarden/buildwarden-driver-container/container-release; M=$L/.scratch/buildwarden/buildwarden/container-release
unset WARDEN_CTR_CLI; cd $O/cases
# r <name> <command...>: its output, exit code and seconds go to the log
r() { local n=$1 s; shift; s=$(date +%s); echo "== $n: $(echo "$*" | sed "s|$N|N|g; s|$M|M|g; s|$O|R|g; s|$OW|R|g")"; "$@" 2>&1 | tr -d '\r'; echo "exit ${PIPESTATUS[0]} in $(( $(date +%s)-s ))s"; }
none() { for d in "$@"; do [ -e $O/out/$d ] && echo "LEFT out/$d: $(ls $O/out/$d | tr '\n' ' ')" || echo "no output directory $d"; done; }
left() { echo "containers: [$(podman ps -aq | tr '\n' ' ')] networks: [$(podman network ls --format '{{.Name}}' | tr '\n' ' ')]"; }

```

## 1-stopped.sh

```sh
. /c/Users/jeff/buildwarden-loop/.scratch/r31/lib.sh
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
r old-only-which $M/dist/warden.exe driver which --guest container:linux
( export PATH="$O/oldname:$PATH"; r names2-list $N/dist/warden.exe driver list; r names2 $N/dist/warden.exe build --driver container --dockerfile df/Dockerfile --output $OW/out/oldname df; none oldname )
( export PATH="$N/dist:$PATH"; r old-list $M/dist/warden.exe driver list; r old-which $M/dist/warden.exe driver which --guest container:linux )

```

## 2-main.sh

```sh
. /c/Users/jeff/buildwarden-loop/.scratch/r31/lib.sh; W=$N/dist/warden.exe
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
r in-si $W build --driver podman --script si/build.sh --image alpine:3.20 --output $OW/out/in-si si; j in-si
( export WARDEN_RELAY_IMAGE=localhost/r31-no-such-relay:v0; r in-norelay $W build --driver podman --dockerfile df/Dockerfile --output $OW/out/in-norelay df )
( export WARDEN_IMAGE=localhost/r31-unused:v0; r in-unused $W build --driver podman --dockerfile df/Dockerfile --output $OW/out/in-unused df; head -1 $O/out/in-unused/relay.log )
r in-sonly $W build --driver podman --script si/build.sh --output $OW/out/in-sonly si
r in-ionly $W build --driver podman --image alpine:3.20 --output $OW/out/in-ionly si
( cd both; ls; r in-none $W build --driver podman --output $OW/out/in-none )
none in-sonly in-ionly in-none; left
echo "## relay 2 to 4"
for c in r2a r2b; do r $c $W build --driver podman --config $OW/$c.toml --dockerfile c1/Dockerfile --output $OW/out/$c c1; i $c; done
r relimg podman build -q -t localhost/r31-relay:v1 $OW/relimg
r r3a $W build --driver podman --config $OW/r3a.toml --dockerfile c1/Dockerfile --output $OW/out/r3a c1; i r3a
r r3b $W build --driver podman --config $OW/r3b.toml --dockerfile df/Dockerfile --output $OW/out/r3b df
r r3c $W build --driver podman --config $OW/r3c.toml --dockerfile df/Dockerfile --output $OW/out/r3c df
MSYS2_ARG_CONV_EXCL='*' r r3c-run podman run --rm alpine:3.20 --mode=container --claim-addr=0.0.0.0:8301 --build-if=eth0
for c in r4a r4b; do r $c $W build --driver podman --config $OW/$c.toml --dockerfile df/Dockerfile --output $OW/out/$c df; done; none r4a r4b; left
date -u

```

## 3-onefile.sh

```sh
. /c/Users/jeff/buildwarden-loop/.scratch/r31/lib.sh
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
. /c/Users/jeff/buildwarden-loop/.scratch/r31/lib.sh; cd $N; R=dist/release; A=$O/rel/alone; mkdir -p $A $O/rel/w
echo "## 1"; for n in finch podman docker; do r check-$n go tool driver-release check $R/registry-entry-$n-windows-amd64.json $R/warden-driver-container-windows-amd64.exe; done
echo "## 2"; cp $R/warden-driver-container-windows-amd64.exe $A/warden-driver-podman.exe
r rel-static make driver-conformance DRIVER="$(cygpath -m $A)/warden-driver-podman.exe" DRIVER_CONFORMANCE_FLAGS="--tier static"
echo "## 3"; imgs() { podman images -a --no-trunc --format '{{.ID}} {{.Repository}}:{{.Tag}}' | sort; }; imgs > $O/rel/i0
( cd $O/cases; export PATH="$A:$PATH"; r rel-list $N/dist/warden.exe driver list; r rel-doctor $N/dist/warden.exe doctor --driver podman
r rel-build $N/dist/warden.exe build --driver podman --dockerfile df/Dockerfile --output $OW/out/rel-build df ); grep -E '"(version|path|found|sha256)"' $O/out/rel-build/driver.json
imgs | diff $O/rel/i0 - && echo "no image built or pulled"; left
echo "## 4"; PUB=ghcr.io/buildwarden/holder@sha256:c0abf7ad061cc7f010650ac3dd39f0abc1e075b595ed6086f5e1f5de294245d3; NET=localhost/warden-netns:664961c598f3dc34
podman image exists $PUB; echo "published holder here before: exit $? (1 is no)"; podman images --digests | grep ghcr.io || echo "no ghcr.io image"
r native-make make build VERSION=0.0.0-native HOLDER_IMAGE=$PUB NETNS_IMAGE=$NET
cd $O/cases; for i in 1 2; do imgs > $O/rel/i$i; r native-$i $N/dist/warden.exe build --driver podman --dockerfile c1/Dockerfile --output $OW/out/native-$i c1; r native-$i-inspect $N/dist/warden.exe inspect $OW/out/native-$i; grep -E '"(version|sha256)"' $O/out/native-$i/driver.json; imgs | diff $O/rel/i$i - && echo "no image added by build $i"; done
podman image exists $PUB; echo "published holder here after: exit $?"; podman images --digests | grep ghcr.io; left
cd $N; r dev-again make build; r dev-list $N/dist/warden.exe driver list; git status --porcelain

```

## 4-int.sh

```sh
. /c/Users/jeff/buildwarden-loop/.scratch/r31/lib.sh; W=$N/dist/warden.exe; NW=$(cygpath -m $N); MW=$(cygpath -m $M)
export PATH="$N/dist:$PATH"
OLD="--driver container --runtime podman"
int() { x=$1; mode=$2; w=$3; shift 3; echo "== int-$x-$mode"; $O/interrupt.exe -mode $mode -log $OW/int-$x-$mode.log -- $w build "$@" --dockerfile slow/Dockerfile --output $OW/out/int-$x-$mode slow; echo "helper exit $?"; tr -d '\r' < $O/int-$x-$mode.log.helper | grep -E 'Terminate|Generate|exit code|alive|before the pattern'; grep -E 'Interrupted|interrupted|ERROR|FAILED|To fix' $O/int-$x-$mode.log | cut -c1-300; left; }
for m in ctrlc kill-driver kill-warden; do int new $m $NW/dist/warden.exe --driver podman; done
r clean-new $W clean --driver podman; left
for m in ctrlc kill-driver kill-warden; do int old $m $MW/dist/warden.exe $OLD; done
r clean-old $M/dist/warden.exe clean --driver container --runtime podman; left
echo "## the old copy"
o() { n=$1; shift; r old-$n $M/dist/warden.exe build --driver container --output $OW/out/old-$n "$@" | grep -vE '^(Copying|Writing|Getting|Trying|\([0-9]|fetch|Executing b|Executing c|STEP|-->|COMMIT|Successfully|[0-9a-f]{64}$)'; }
r old-doctor $M/dist/warden.exe doctor --driver container --runtime podman
o df --runtime podman --dockerfile c1/Dockerfile c1; grep -E '"(name|path|found)"' $O/out/old-df/driver.json; r old-inspect $M/dist/warden.exe inspect $OW/out/old-df | grep -E '^==|^exit|SIGNATURES|COMPLETENESS'
o noruntime --dockerfile df/Dockerfile df
o si --runtime podman --script si/build.sh --image alpine:3.20 si
( export WARDEN_RELAY_IMAGE=localhost/r31-no-such-relay:v0; o norelay --runtime podman --dockerfile df/Dockerfile df )
( export WARDEN_IMAGE=localhost/r31-unused:v0; o unused --runtime podman --dockerfile df/Dockerfile df )
o sonly --runtime podman --script si/build.sh si; o ionly --runtime podman --image alpine:3.20 si; ( cd both; o none --runtime podman ); none old-sonly old-ionly old-none; left
echo "## clean beside running builds of both"
$W build --driver podman --dockerfile long/Dockerfile --output $OW/out/both-new long > $O/both-new.log 2>&1 & p1=$!
$M/dist/warden.exe build $OLD --dockerfile long/Dockerfile --output $OW/out/both-old long > $O/both-old.log 2>&1 & p2=$!
for i in $(seq 90); do grep -q started-long-step $O/both-new.log && grep -q started-long-step $O/both-old.log && break; sleep 1; done
echo "both running: $(grep -c started-long-step $O/both-new.log) $(grep -c started-long-step $O/both-old.log)"; podman ps --format '{{.Names}} {{.Image}}'
r clean-old-beside $M/dist/warden.exe clean --driver container --runtime podman
r clean-new-beside $W clean --driver podman
echo "after both cleans:"; podman ps --format '{{.Names}} {{.Image}}'; echo "still running: $(jobs -r | wc -l)"
wait $p1; echo "new build exit $?"; wait $p2; echo "old build exit $?"
grep -hE '^finished|SUCCEEDED|FAILED|ERROR' $O/both-new.log $O/both-old.log; left

```

## 5-suites.sh

```sh
. /c/Users/jeff/buildwarden-loop/.scratch/r31/lib.sh; cd $N
s() { n=$1; shift; { echo "\$ $*"; date -u; "$@"; echo "exit $?"; date -u; left; } > $O/$n.log 2>&1; echo "$n $(grep '^exit' $O/$n.log)"; }
s 5-conf-podman make driver-conformance RUNTIME=podman DRIVER_CONFORMANCE_FLAGS="--base-image alpine:3.20 --skip shell"
s 5-build-link make build-link RUNTIME=podman
s 5-conf-old make driver-conformance DRIVER="$(cygpath -m $M)/dist/warden-driver-container.exe" DRIVER_CONFORMANCE_FLAGS="--driver-arg --runtime=podman --base-image alpine:3.20 --skip shell"

```

## Output: 1-stopped

```
== list: N/dist/warden.exe driver list
NAME           VERSION  RUNS                                                                                                                              FOUND
finch          dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\container-release\dist\warden-driver-finch.exe   beside warden
podman         dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\container-release\dist\warden-driver-podman.exe  beside warden
docker         dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\container-release\dist\warden-driver-docker.exe  beside warden
qemu           dev      (the old copy compiled into warden)                                                                                               linked
vz             -        -                                                                                                                                 not found
hyperv         dev      (the old copy compiled into warden)                                                                                               linked
firecracker    dev      (the old copy compiled into warden)                                                                                               linked
container      -        -                                                                                                                                 not found
warden driver install puts drivers in C:\Users\jeff\AppData\Local\warden\drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0 in 1s
== which: N/dist/warden.exe driver which --guest container:linux --json
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
{"guest":"container:linux/amd64","guest_source":"--guest","driver":"podman","driver_source":"first that fits","candidates":[{"name":"vz","path":"","found":"","state":"passed-over","reason":"not installed"},{"name":"hyperv","path":"C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden-driver-container\\container-release\\dist\\warden.exe","found":"linked","state":"passed-over","reason":"runs vm:windows/amd64, not container:linux/amd64"},{"name":"firecracker","path":"C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden-driver-container\\container-release\\dist\\warden.exe","found":"linked","state":"passed-over","reason":"the copy linked into warden runs on linux/amd64, not windows/amd64"},{"name":"qemu","path":"C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden-driver-container\\container-release\\dist\\warden.exe","found":"linked","state":"passed-over","reason":"the copy linked into warden runs on darwin/arm64, linux/arm64, windows/arm64, not windows/amd64"},{"name":"finch","path":"C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden-driver-container\\container-release\\dist\\warden-driver-finch.exe","found":"beside-warden","state":"passed-over","reason":"finch is not on PATH"},{"name":"podman","path":"C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden-driver-container\\container-release\\dist\\warden-driver-podman.exe","found":"beside-warden","state":"selected","reason":""},{"name":"docker","path":"","found":"","state":"not-considered","reason":""}]}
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
exit 1 in 1s
== names1-docker: N/dist/warden.exe build --driver docker --dockerfile df/Dockerfile --output R/out/nodocker df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: driver "docker": docker is not on PATH
  To fix: see https://github.com/buildwarden/buildwarden-driver-container/blob/main/docs/guide.md#requirements
exit 1 in 0s
no output directory nodocker
== names3-env: env WARDEN_CTR_CLI=podman N/dist/warden.exe build --driver podman --dockerfile df/Dockerfile --output R/out/s1 df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] ERROR: podman does not read the settings of the old container driver:
  WARDEN_CTR_CLI: unset it, and name the runtime as the driver, as --driver podman
  To fix: change each as its line says, or run the old copy with --driver container
exit 1 in 1s
no output directory s1
== names3-key: N/dist/warden.exe build --driver podman --config R/old-key.toml --dockerfile df/Dockerfile --output R/out/s2 df
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r31\old-key.toml (--config)
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] ERROR: podman does not read the settings of the old container driver:
  [driver.container] relay_image in C:\Users\jeff\buildwarden-loop\.scratch\r31\old-key.toml: write it as [driver.podman] relay_image
  To fix: change each as its line says, or run the old copy with --driver container
exit 1 in 0s
no output directory s2
== names3-flag: N/dist/warden.exe build --driver podman --runtime podman --dockerfile df/Dockerfile --output R/out/s3 df
[warden] ERROR: unknown flag --runtime for driver "podman"
  To fix: name the runtime as the driver: --driver podman
exit 1 in 0s
no output directory s3
== old-only-which: M/dist/warden.exe driver which --guest container:linux
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: none for container:linux/amd64 (driver: first that fits; guest: --guest)
  vz           not installed
  hyperv       runs vm:windows/amd64, not container:linux/amd64
  firecracker  the copy linked into warden runs on linux/amd64, not windows/amd64
  qemu         the copy linked into warden runs on darwin/arm64, linux/arm64, windows/arm64, not windows/amd64
  finch        not installed
  podman       not installed
  docker       not installed
[warden] ERROR: no driver fits container:linux/amd64 (--guest):
  vz: not installed
  hyperv: runs vm:windows/amd64, not container:linux/amd64
  firecracker: the copy linked into warden runs on linux/amd64, not windows/amd64
  qemu: the copy linked into warden runs on darwin/arm64, linux/arm64, windows/arm64, not windows/amd64
  finch: not installed
  podman: not installed
  docker: not installed
  To fix: install the driver of the runtime you have: warden-driver-finch, warden-driver-podman or warden-driver-docker (https://github.com/buildwarden/buildwarden-driver-container), ask for another guest with --guest, or name a driver with --driver; --driver container runs the old copy that came with warden
exit 1 in 0s
== names2-list: N/dist/warden.exe driver list
NAME           VERSION  RUNS                                                                                                                              FOUND
finch          dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\container-release\dist\warden-driver-finch.exe   beside warden
podman         dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\container-release\dist\warden-driver-podman.exe  beside warden
docker         dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\container-release\dist\warden-driver-docker.exe  beside warden
qemu           dev      (the old copy compiled into warden)                                                                                               linked
vz             -        -                                                                                                                                 not found
hyperv         dev      (the old copy compiled into warden)                                                                                               linked
firecracker    dev      (the old copy compiled into warden)                                                                                               linked
container      -        C:\Users\jeff\buildwarden-loop\.scratch\r31\oldname\warden-driver-container.exe                                                   PATH
                          the old container driver, used only when named: finch, podman and docker replace it
                          gives no version: driver defect: the driver "container" (C:\Users\jeff\buildwarden-loop\.scratch\r31\oldname\warden-driver-container.exe) exited 1 from describe  
warden driver install puts drivers in C:\Users\jeff\AppData\Local\warden\drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0 in 1s
== names2: N/dist/warden.exe build --driver container --dockerfile df/Dockerfile --output R/out/oldname df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: driver defect: the driver "container" (C:\Users\jeff\buildwarden-loop\.scratch\r31\oldname\warden-driver-container.exe) exited 1 from describe
  The driver's last output:
    [warden] driver: this file is the driver finch, podman or docker, by its name, and it is named warden-driver-container.exe
      To fix: name it warden-driver-finch.exe, warden-driver-podman.exe or warden-driver-docker.exe

  This is a bug in the driver "container" (C:\Users\jeff\buildwarden-loop\.scratch\r31\oldname\warden-driver-container.exe); report it to whoever provides it

exit 1 in 0s
no output directory oldname
== old-list: M/dist/warden.exe driver list
NAME           VERSION  RUNS                                                                                                                              FOUND
finch          dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\container-release\dist\warden-driver-finch.exe   PATH
podman         dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\container-release\dist\warden-driver-podman.exe  PATH
docker         dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\container-release\dist\warden-driver-docker.exe  PATH
qemu           dev      (the old copy compiled into warden)                                                                                               linked
vz             -        -                                                                                                                                 not found
hyperv         dev      (the old copy compiled into warden)                                                                                               linked
firecracker    dev      (the old copy compiled into warden)                                                                                               linked
container      dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden\container-release\dist\warden-driver-container.exe                beside warden
                          the old container driver, used only when named: finch, podman and docker replace it
warden driver install puts drivers in C:\Users\jeff\AppData\Local\warden\drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0 in 0s
== old-which: M/dist/warden.exe driver which --guest container:linux
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: podman for container:linux/amd64 (driver: first that fits; guest: --guest)
  vz           not installed
  hyperv       runs vm:windows/amd64, not container:linux/amd64
  firecracker  the copy linked into warden runs on linux/amd64, not windows/amd64
  qemu         the copy linked into warden runs on darwin/arm64, linux/arm64, windows/arm64, not windows/amd64
  finch        finch is not on PATH
  podman       fits (C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\container-release\dist\warden-driver-podman.exe)
  docker       not considered
exit 0 in 0s

```

## Output: 2-main

```
Mon Dec 28 17:11:42 UTC 2026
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
[warden] Build ID: akt1ko5x
[warden] Downloading relay 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/
[warden] Building relay image: warden-relay-image:a05312d595c20d7135cec6c386744c4750a2d3a96e6760ffcd37d8368ddfeea0
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...
Getting image source signatures
Copying blob sha256:25f1d6b1951ac8eb3740558fe94cb83d377bdadf95fd9f98b50d2e1b96130471
Copying config sha256:bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
Writing manifest to image destination
bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
fetch https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/APKINDEX.tar.gz
fetch https://dl-cdn.alpinelinux.org/alpine/v3.20/community/x86_64/APKINDEX.tar.gz
(1/10) Installing ca-certificates (20261020-r0)
(2/10) Installing brotli-libs (1.1.0-r2)
(3/10) Installing c-ares (1.33.1-r0)
(4/10) Installing libunistring (1.2-r0)
(5/10) Installing libidn2 (2.3.7-r0)
(6/10) Installing nghttp2-libs (1.62.1-r0)
(7/10) Installing libpsl (0.21.5-r1)
(8/10) Installing zstd-libs (1.5.6-r0)
(9/10) Installing libcurl (8.14.1-r2)
(10/10) Installing curl (8.14.1-r2)
Executing busybox-1.36.1-r31.trigger
Executing ca-certificates-20261020-r0.trigger
OK: 13 MiB in 24 packages
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/c1-1)
exit 0 in 23s
== inspect-c1-1: N/dist/warden.exe inspect R/out/c1-1
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 0s
2026-12-28T17:11:55.574Z INFO relay 1.0.0-dev.1 started: mode container, claim address 0.0.0.0:8301, build interface eth0
  "name": "podman",
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden-driver-container\\container-release\\dist\\warden-driver-podman.exe",
  "sha256": "35fb30e1d038599e6788788649d690e9760e7996d8035ddc8ff3afa7bfa6e4c2",
  "found": "beside-warden",
== c1-2: N/dist/warden.exe build --driver podman --dockerfile c1/Dockerfile --output R/out/c1-2 c1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: 59jqexuw
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...
Getting image source signatures
Copying blob sha256:25f1d6b1951ac8eb3740558fe94cb83d377bdadf95fd9f98b50d2e1b96130471
Copying config sha256:bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
Writing manifest to image destination
bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
fetch https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/APKINDEX.tar.gz
[warden] Executing build...
fetch https://dl-cdn.alpinelinux.org/alpine/v3.20/community/x86_64/APKINDEX.tar.gz
(1/10) Installing ca-certificates (20261020-r0)
(2/10) Installing brotli-libs (1.1.0-r2)
(3/10) Installing c-ares (1.33.1-r0)
(4/10) Installing libunistring (1.2-r0)
(5/10) Installing libidn2 (2.3.7-r0)
(6/10) Installing nghttp2-libs (1.62.1-r0)
(7/10) Installing libpsl (0.21.5-r1)
(8/10) Installing zstd-libs (1.5.6-r0)
(9/10) Installing libcurl (8.14.1-r2)
(10/10) Installing curl (8.14.1-r2)
Executing busybox-1.36.1-r31.trigger
Executing ca-certificates-20261020-r0.trigger
OK: 13 MiB in 24 packages
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/c1-2)
exit 0 in 19s
== inspect-c1-2: N/dist/warden.exe inspect R/out/c1-2
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 0s
2026-12-28T17:12:15.434Z INFO relay 1.0.0-dev.1 started: mode container, claim address 0.0.0.0:8301, build interface eth0
containers: [] networks: [podman ]
== none-named: N/dist/warden.exe build --guest container:linux --dockerfile df/Dockerfile --output R/out/none-named df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: first that fits; guest: --guest)
[warden] input: df/Dockerfile (--dockerfile)
[warden] Build ID: nyd7ebqw
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...
Getting image source signatures
Copying blob sha256:25f1d6b1951ac8eb3740558fe94cb83d377bdadf95fd9f98b50d2e1b96130471
Copying config sha256:bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
Writing manifest to image destination
bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
small build ran
[warden] Executing build...
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/none-named)
exit 0 in 18s
  "name": "podman",
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden-driver-container\\container-release\\dist\\warden-driver-podman.exe",
  "sha256": "35fb30e1d038599e6788788649d690e9760e7996d8035ddc8ff3afa7bfa6e4c2",
  "found": "beside-warden",
## input
== in-si: N/dist/warden.exe build --driver podman --script si/build.sh --image alpine:3.20 --output R/out/in-si si
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script si/build.sh in alpine:3.20 (--script, --image)
[warden] Build ID: mwmanabt
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...
Getting image source signatures
Copying blob sha256:25f1d6b1951ac8eb3740558fe94cb83d377bdadf95fd9f98b50d2e1b96130471
Copying config sha256:bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
Writing manifest to image destination
bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
script build ran in 3.20.10
[warden] Executing build...
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/in-si)
exit 0 in 19s
  "name": "podman",
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden-driver-container\\container-release\\dist\\warden-driver-podman.exe",
  "sha256": "35fb30e1d038599e6788788649d690e9760e7996d8035ddc8ff3afa7bfa6e4c2",
  "found": "beside-warden",
== in-norelay: N/dist/warden.exe build --driver podman --dockerfile df/Dockerfile --output R/out/in-norelay df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile)
[warden] Build ID: 567tp89o
[warden] Pulling relay image: localhost/r31-no-such-relay:v0
Trying to pull localhost/r31-no-such-relay:v0...
Error: unable to copy from source docker://localhost/r31-no-such-relay:v0: initializing source docker://localhost/r31-no-such-relay:v0: pinging container registry localhost: Get "https://localhost/v2/": dial tcp 127.0.0.1:443: connect: connection refused
[warden] Tearing down environment...
[warden] driver podman: the relay image: error pulling image localhost/r31-no-such-relay:v0: exit status 125
warden: build FAILED
[warden] ERROR: the relay image: error pulling image localhost/r31-no-such-relay:v0: exit status 125
  To fix: check that WARDEN_RELAY_IMAGE names an image the container runtime has or can pull
exit 1 in 6s
== in-unused: N/dist/warden.exe build --driver podman --dockerfile df/Dockerfile --output R/out/in-unused df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile; not used: WARDEN_IMAGE)
[warden] Build ID: hhrtnx04
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...
Getting image source signatures
Copying blob sha256:25f1d6b1951ac8eb3740558fe94cb83d377bdadf95fd9f98b50d2e1b96130471
Copying config sha256:bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
Writing manifest to image destination
bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
small build ran
[warden] Executing build...
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/in-unused)
exit 0 in 19s
2026-12-28T17:13:19.266Z INFO relay 1.0.0-dev.1 started: mode container, claim address 0.0.0.0:8301, build interface eth0
== in-sonly: N/dist/warden.exe build --driver podman --script si/build.sh --output R/out/in-sonly si
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] ERROR: si/build.sh (--script) needs an image to run in container:linux/amd64
  To fix: name one with it, as --image alpine:3.21
exit 1 in 0s
== in-ionly: N/dist/warden.exe build --driver podman --image alpine:3.20 --output R/out/in-ionly si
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
exit 1 in 1s
no output directory in-sonly
no output directory in-ionly
no output directory in-none
containers: [] networks: [podman ]
## relay 2 to 4
== r2a: N/dist/warden.exe build --driver podman --config R/r2a.toml --dockerfile c1/Dockerfile --output R/out/r2a c1
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r31\r2a.toml (--config)
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: wf99w64g
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...
Getting image source signatures
Copying blob sha256:25f1d6b1951ac8eb3740558fe94cb83d377bdadf95fd9f98b50d2e1b96130471
Copying config sha256:bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
Writing manifest to image destination
bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
fetch https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/APKINDEX.tar.gz
[warden] Executing build...
fetch https://dl-cdn.alpinelinux.org/alpine/v3.20/community/x86_64/APKINDEX.tar.gz
(1/10) Installing ca-certificates (20261020-r0)
(2/10) Installing brotli-libs (1.1.0-r2)
(3/10) Installing c-ares (1.33.1-r0)
(4/10) Installing libunistring (1.2-r0)
(5/10) Installing libidn2 (2.3.7-r0)
(6/10) Installing nghttp2-libs (1.62.1-r0)
(7/10) Installing libpsl (0.21.5-r1)
(8/10) Installing zstd-libs (1.5.6-r0)
(9/10) Installing libcurl (8.14.1-r2)
(10/10) Installing curl (8.14.1-r2)
Executing busybox-1.36.1-r31.trigger
Executing ca-certificates-20261020-r0.trigger
OK: 13 MiB in 24 packages
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/r2a)
exit 0 in 20s
== inspect-r2a: N/dist/warden.exe inspect R/out/r2a
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 0s
2026-12-28T17:13:39.243Z INFO relay 1.0.0-dev.1 started: mode container, claim address 0.0.0.0:8301, build interface eth0
== r2b: N/dist/warden.exe build --driver podman --config R/r2b.toml --dockerfile c1/Dockerfile --output R/out/r2b c1
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r31\r2b.toml (--config)
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: wget011x
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...
Getting image source signatures
Copying blob sha256:25f1d6b1951ac8eb3740558fe94cb83d377bdadf95fd9f98b50d2e1b96130471
Copying config sha256:bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
Writing manifest to image destination
bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
fetch https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/APKINDEX.tar.gz
[warden] Executing build...
fetch https://dl-cdn.alpinelinux.org/alpine/v3.20/community/x86_64/APKINDEX.tar.gz
(1/10) Installing ca-certificates (20261020-r0)
(2/10) Installing brotli-libs (1.1.0-r2)
(3/10) Installing c-ares (1.33.1-r0)
(4/10) Installing libunistring (1.2-r0)
(5/10) Installing libidn2 (2.3.7-r0)
(6/10) Installing nghttp2-libs (1.62.1-r0)
(7/10) Installing libpsl (0.21.5-r1)
(8/10) Installing zstd-libs (1.5.6-r0)
(9/10) Installing libcurl (8.14.1-r2)
(10/10) Installing curl (8.14.1-r2)
Executing busybox-1.36.1-r31.trigger
Executing ca-certificates-20261020-r0.trigger
OK: 13 MiB in 24 packages
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/r2b)
exit 0 in 19s
== inspect-r2b: N/dist/warden.exe inspect R/out/r2b
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 0s
2026-12-28T17:13:58.726Z INFO relay 1.0.0-dev.1 started: mode container, claim address 0.0.0.0:8301, build interface eth0
== relimg: podman build -q -t localhost/r31-relay:v1 R/relimg
be90f3638c6abb851fa4145d07decef37928cbc1912bb518f62bebfb20b85d02
exit 0 in 1s
== r3a: N/dist/warden.exe build --driver podman --config R/r3a.toml --dockerfile c1/Dockerfile --output R/out/r3a c1
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r31\r3a.toml (--config)
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: 8o9ju38p
[warden] Using relay image: localhost/r31-relay:v1
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...
Getting image source signatures
Copying blob sha256:25f1d6b1951ac8eb3740558fe94cb83d377bdadf95fd9f98b50d2e1b96130471
Copying config sha256:bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
Writing manifest to image destination
bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
fetch https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/APKINDEX.tar.gz
[warden] Executing build...
fetch https://dl-cdn.alpinelinux.org/alpine/v3.20/community/x86_64/APKINDEX.tar.gz
(1/10) Installing ca-certificates (20261020-r0)
(2/10) Installing brotli-libs (1.1.0-r2)
(3/10) Installing c-ares (1.33.1-r0)
(4/10) Installing libunistring (1.2-r0)
(5/10) Installing libidn2 (2.3.7-r0)
(6/10) Installing nghttp2-libs (1.62.1-r0)
(7/10) Installing libpsl (0.21.5-r1)
(8/10) Installing zstd-libs (1.5.6-r0)
(9/10) Installing libcurl (8.14.1-r2)
(10/10) Installing curl (8.14.1-r2)
Executing busybox-1.36.1-r31.trigger
Executing ca-certificates-20261020-r0.trigger
OK: 13 MiB in 24 packages
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/r3a)
exit 0 in 20s
== inspect-r3a: N/dist/warden.exe inspect R/out/r3a
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
✅ GET http://example.com/ (577 bytes)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 0s
2026-12-28T17:14:19.249Z INFO relay 1.0.0-dev.1 started: mode container, claim address 0.0.0.0:8301, build interface eth0
== r3b: N/dist/warden.exe build --driver podman --config R/r3b.toml --dockerfile df/Dockerfile --output R/out/r3b df
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r31\r3b.toml (--config)
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile)
[warden] Build ID: dyb7935y
[warden] Pulling relay image: localhost/r31-no-such-relay:v0
Trying to pull localhost/r31-no-such-relay:v0...
Error: unable to copy from source docker://localhost/r31-no-such-relay:v0: initializing source docker://localhost/r31-no-such-relay:v0: pinging container registry localhost: Get "https://localhost/v2/": dial tcp 127.0.0.1:443: connect: connection refused
[warden] Tearing down environment...
[warden] driver podman: the relay image: error pulling image localhost/r31-no-such-relay:v0: exit status 125
warden: build FAILED
[warden] ERROR: the relay image: error pulling image localhost/r31-no-such-relay:v0: exit status 125
  To fix: check that [driver.podman] relay_image in C:\Users\jeff\buildwarden-loop\.scratch\r31\r3b.toml names an image the container runtime has or can pull
exit 1 in 6s
== r3c: N/dist/warden.exe build --driver podman --config R/r3c.toml --dockerfile df/Dockerfile --output R/out/r3c df
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r31\r3c.toml (--config)
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile)
[warden] Build ID: q0m3yek8
[warden] Using relay image: alpine:3.20
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...
Getting image source signatures
Copying blob sha256:25f1d6b1951ac8eb3740558fe94cb83d377bdadf95fd9f98b50d2e1b96130471
Copying config sha256:bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
Writing manifest to image destination
bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
[warden] Allocating network...
[warden] Starting relay...
[warden] Tearing down environment...
[warden] driver podman: the relay (alpine:3.20) cannot be run: Error: crun: executable file `--mode=container` not found in $PATH: No such file or directory: OCI runtime attempted to invoke a command that was not found
warden: build FAILED
[warden] ERROR: the relay (alpine:3.20) cannot be run: Error: crun: executable file `--mode=container` not found in $PATH: No such file or directory: OCI runtime attempted to invoke a command that was not found
  To fix: check that [driver.podman] relay_image in C:\Users\jeff\buildwarden-loop\.scratch\r31\r3c.toml names a relay for this machine, or an image whose entry point is one
exit 1 in 13s
== r3c-run: podman run --rm alpine:3.20 --mode=container --claim-addr=0.0.0.0:8301 --build-if=eth0
Error: preparing container 244ee1a1d9ed3f6d8787f68d1ce41daf743547bc8061307452a0b97c59a05fc5 for attach: crun: executable file `--mode=container` not found in $PATH: No such file or directory: OCI runtime attempted to invoke a command that was not found
exit 127 in 1s
== r4a: N/dist/warden.exe build --driver podman --config R/r4a.toml --dockerfile df/Dockerfile --output R/out/r4a df
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r31\r4a.toml (--config)
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile)
[warden] driver podman: [driver.podman] relay_image in C:\Users\jeff\buildwarden-loop\.scratch\r31\r4a.toml and [driver.podman] relay_source in C:\Users\jeff\buildwarden-loop\.scratch\r31\r4a.toml are both set: a named relay image is not taken from a release
[warden] ERROR: [driver.podman] relay_image in C:\Users\jeff\buildwarden-loop\.scratch\r31\r4a.toml and [driver.podman] relay_source in C:\Users\jeff\buildwarden-loop\.scratch\r31\r4a.toml are both set: a named relay image is not taken from a release
  To fix: remove one of them; to keep relay_source for other drivers, set it under their own [driver.<name>] tables
exit 1 in 0s
== r4b: N/dist/warden.exe build --driver podman --config R/r4b.toml --dockerfile df/Dockerfile --output R/out/r4b df
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r31\r4b.toml (--config)
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile)
[warden] driver podman: [driver.podman] relay_image in C:\Users\jeff\buildwarden-loop\.scratch\r31\r4b.toml is "dev": the driver no longer builds a relay from source
[warden] ERROR: [driver.podman] relay_image in C:\Users\jeff\buildwarden-loop\.scratch\r31\r4b.toml is "dev": the driver no longer builds a relay from source
  To fix: remove it to use the released relay, or set relay_source to a relay binary you built
exit 1 in 1s
no output directory r4a
no output directory r4b
containers: [] networks: [podman ]
Mon Dec 28 17:14:52 UTC 2026

```

## Output: 3-onefile

```
holder localhost/warden-holder:b1680361a7f27256 netns localhost/warden-netns:664961c598f3dc34
build 1: 0
build 4: 0
## 1
which: no go in (/c/Users/jeff/buildwarden-loop/.scratch/r31/one/alone:/c/Program Files/RedHat/Podman:/c/WINDOWS/system32:/c/WINDOWS:/c/WINDOWS/System32/WindowsPowerShell/v1.0:/usr/bin:/bin)
no go on PATH
== of1-list: R/one/w/warden.exe driver list
podman         dev      C:\Users\jeff\buildwarden-loop\.scratch\r31\one\alone\warden-driver-podman.exe  PATH
exit 0 in 0s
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
exit 0 in 1s
== of1: R/one/w/warden.exe build --driver podman --dockerfile c1/Dockerfile --output R/out/of1 c1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: 44fjmnzb
[warden] Pulling image: alpine:3.20
bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
OK: 13 MiB in 24 packages
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/of1)
exit 0 in 14s
== of1-inspect: R/one/w/warden.exe inspect R/out/of1
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 0s
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r31\\one\\alone\\warden-driver-podman.exe",
  "found": "PATH",
no image built
in alone: warden-driver-podman.exe 
containers: [] networks: [podman ]
## 2
which: no go in (/c/Users/jeff/buildwarden-loop/.scratch/r31/one/junk:/c/Program Files/RedHat/Podman:/c/WINDOWS/system32:/c/WINDOWS:/c/WINDOWS/System32/WindowsPowerShell/v1.0:/usr/bin:/bin)
no go on PATH
== of2-list: R/one/w/warden.exe driver list
podman         dev      C:\Users\jeff\buildwarden-loop\.scratch\r31\one\junk\warden-driver-podman.exe  PATH
exit 0 in 0s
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
exit 0 in 1s
== of2: R/one/w/warden.exe build --driver podman --dockerfile c1/Dockerfile --output R/out/of2 c1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: pf8y229r
[warden] Pulling image: alpine:3.20
bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
OK: 13 MiB in 24 packages
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/of2)
exit 0 in 14s
== of2-inspect: R/one/w/warden.exe inspect R/out/of2
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 0s
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r31\\one\\junk\\warden-driver-podman.exe",
  "found": "PATH",
no image built
in junk: warden-driver-podman.exe warden-io 
containers: [] networks: [podman ]
## 3
which: no go in (/c/Users/jeff/buildwarden-loop/.scratch/r31/one/distcopy:/c/Program Files/RedHat/Podman:/c/WINDOWS/system32:/c/WINDOWS:/c/WINDOWS/System32/WindowsPowerShell/v1.0:/usr/bin:/bin)
no go on PATH
== of3-list: R/one/w/warden.exe driver list
podman         dev      C:\Users\jeff\buildwarden-loop\.scratch\r31\one\distcopy\warden-driver-podman.exe  PATH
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
[warden] Build ID: 54z3ri64
[warden] Tearing down environment...
[warden] driver podman: holder image: building ./cmd/warden-pause from source: C:\Users\jeff\buildwarden-loop\.scratch\r31\one\distcopy\warden-driver-podman.exe (version dev) is not inside a buildwarden-driver-container source tree
warden: build FAILED
[warden] ERROR: holder image: building ./cmd/warden-pause from source: C:\Users\jeff\buildwarden-loop\.scratch\r31\one\distcopy\warden-driver-podman.exe (version dev) is not inside a buildwarden-driver-container source tree
  To fix: run 'make build' in the container driver's source tree (buildwarden/buildwarden-driver-container) and use a driver of its dist
exit 1 in 1s
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r31\\one\\distcopy\\warden-driver-podman.exe",
  "found": "PATH",
no image built
in distcopy: warden-driver-podman.exe 
containers: [] networks: [podman ]
## 4
which: no go in (/c/Users/jeff/buildwarden-loop/.scratch/r31/one/plain:/c/Program Files/RedHat/Podman:/c/WINDOWS/system32:/c/WINDOWS:/c/WINDOWS/System32/WindowsPowerShell/v1.0:/usr/bin:/bin)
no go on PATH
== of4-list: R/one/w/warden.exe driver list
podman         dev      C:\Users\jeff\buildwarden-loop\.scratch\r31\one\plain\warden-driver-podman.exe  PATH
exit 0 in 1s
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
grep: /c/Users/jeff/buildwarden-loop/.scratch/r31/out/of4/driver.json: No such file or directory
no image built
in plain: warden-driver-podman.exe 
containers: [] networks: [podman ]

```

## Output: 3b-release

```
## 1
== check-finch: go tool driver-release check dist/release/registry-entry-finch-windows-amd64.json dist/release/warden-driver-container-windows-amd64.exe
dist/release/registry-entry-finch-windows-amd64.json: ok, the digest, the platform and the statement; describe was run
exit 0 in 3s
== check-podman: go tool driver-release check dist/release/registry-entry-podman-windows-amd64.json dist/release/warden-driver-container-windows-amd64.exe
dist/release/registry-entry-podman-windows-amd64.json: ok, the digest, the platform and the statement; describe was run
exit 0 in 1s
== check-docker: go tool driver-release check dist/release/registry-entry-docker-windows-amd64.json dist/release/warden-driver-container-windows-amd64.exe
dist/release/registry-entry-docker-windows-amd64.json: ok, the digest, the platform and the statement; describe was run
exit 0 in 0s
## 2
== rel-static: make driver-conformance DRIVER=R/rel/alone/warden-driver-podman.exe DRIVER_CONFORMANCE_FLAGS=--tier static
go build -o dist/driver-conformance.exe \
	github.com/buildwarden/buildwarden/conformance/driver/cmd/driver-conformance
dist/driver-conformance.exe --driver C:/Users/jeff/buildwarden-loop/.scratch/r31/rel/alone/warden-driver-podman.exe --tier static
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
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
ok   static: unlisted commands (DRV-21, DRV-23)
ok   static: contract version (DRV-69)
ok   static: invalid request (DRV-70)
ok   static: reap of an unknown build (DRV-24)
ok   static: run with no start (DRV-50)
ok   static: image-list and doctor (DRV-25, DRV-26)
skip static: ext with no request (DRV-34): ext is not listed
exit 0 in 8s
## 3
== rel-list: N/dist/warden.exe driver list
NAME           VERSION       RUNS                                                                                                                                                        FOUND
finch          dev           C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\container-release\dist\warden-driver-finch.exe                             beside warden
podman         0.0.0-dryrun  C:\Users\jeff\buildwarden-loop\.scratch\r31\rel\alone\warden-driver-podman.exe                                                                              PATH
                               shadows C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\container-release\dist\warden-driver-podman.exe (beside warden)  
docker         dev           C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\container-release\dist\warden-driver-docker.exe                            beside warden
qemu           dev           (the old copy compiled into warden)                                                                                                                         linked
vz             -             -                                                                                                                                                           not found
hyperv         dev           (the old copy compiled into warden)                                                                                                                         linked
firecracker    dev           (the old copy compiled into warden)                                                                                                                         linked
container      -             -                                                                                                                                                           not found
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
[warden] Build ID: dhsplpd1
Trying to pull ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27...
Error: unable to copy from source docker://ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27: initializing source docker://ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27: reading manifest sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27 in ghcr.io/buildwarden/holder: manifest unknown
[warden] Tearing down environment...
[warden] driver podman: holder image: pulling ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27: exit status 125
warden: build FAILED
[warden] ERROR: driver "podman" (C:\Users\jeff\buildwarden-loop\.scratch\r31\rel\alone\warden-driver-podman.exe): holder image: pulling ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27: exit status 125
  The driver's last output:
    [warden] Build ID: dhsplpd1
    Trying to pull ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27...
    Error: unable to copy from source docker://ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27: initializing source docker://ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27: reading manifest sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27 in ghcr.io/buildwarden/holder: manifest unknown
    [warden] Tearing down environment...
    [warden] driver podman: holder image: pulling ghcr.io/buildwarden/holder@sha256:2fe6574c9bc821d649bc809abcb1fa17d1c0f67add1dd3f9a04d88543b92cd27: exit status 125

  This is a bug in the driver "podman" (C:\Users\jeff\buildwarden-loop\.scratch\r31\rel\alone\warden-driver-podman.exe) version 0.0.0-dryrun; report it at https://github.com/buildwarden/buildwarden-driver-container/issues/new

exit 1 in 2s
  "version": "0.0.0-dryrun",
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r31\\rel\\alone\\warden-driver-podman.exe",
  "sha256": "028129557911d93d255c32e447cfc0bcacb5ad31301e0ea8c9f76332cff9df9b",
  "found": "PATH",
      "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden-driver-container\\container-release\\dist\\warden-driver-podman.exe",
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
exit 0 in 3s
== native-1: N/dist/warden.exe build --driver podman --dockerfile c1/Dockerfile --output R/out/native-1 c1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: 2pgxi6qc
Trying to pull ghcr.io/buildwarden/holder@sha256:c0abf7ad061cc7f010650ac3dd39f0abc1e075b595ed6086f5e1f5de294245d3...
Getting image source signatures
Copying blob sha256:1660d18fc0d93115ff708f4e0731f461fc98f85d7c9556100e9c8adf5a4ca18c
Copying config sha256:3deef90cca6c8cb31a71ba2fa0dd01c2779978b647cab53b9f2dae5543c46fd5
Writing manifest to image destination
3deef90cca6c8cb31a71ba2fa0dd01c2779978b647cab53b9f2dae5543c46fd5
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...
Getting image source signatures
Copying blob sha256:25f1d6b1951ac8eb3740558fe94cb83d377bdadf95fd9f98b50d2e1b96130471
Copying config sha256:bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
Writing manifest to image destination
bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
fetch https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/APKINDEX.tar.gz
fetch https://dl-cdn.alpinelinux.org/alpine/v3.20/community/x86_64/APKINDEX.tar.gz
(1/10) Installing ca-certificates (20261020-r0)
(2/10) Installing brotli-libs (1.1.0-r2)
(3/10) Installing c-ares (1.33.1-r0)
(4/10) Installing libunistring (1.2-r0)
(5/10) Installing libidn2 (2.3.7-r0)
(6/10) Installing nghttp2-libs (1.62.1-r0)
(7/10) Installing libpsl (0.21.5-r1)
(8/10) Installing zstd-libs (1.5.6-r0)
(9/10) Installing libcurl (8.14.1-r2)
(10/10) Installing curl (8.14.1-r2)
Executing busybox-1.36.1-r31.trigger
Executing ca-certificates-20261020-r0.trigger
OK: 13 MiB in 24 packages
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/native-1)
exit 0 in 20s
== native-1-inspect: N/dist/warden.exe inspect R/out/native-1
════════════════════════════════════════════════════════════════════════════════
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  oci-image/v1  payload verified
    alpine:3.20 sha256:c64c687cbea9300178b30c95835354e34c4e4febc4badfe27102879de0483b5e (not the payload's own hash: the runtime re-serialized the manifest, or the digest names an index)
════════════════════════════════════════════════════════════════════════════════
✅ ENVIRONMENT alpine:3.20 (13064 bytes)
✅ GET /bootstrap (42 bytes)
✅ GET /build-script (192 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/APKINDEX.tar.gz (473619 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/community/x86_64/APKINDEX.tar.gz (1848338 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/ca-certificates-20261020-r0.apk (133903 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/brotli-libs-1.1.0-r2.apk (416151 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/c-ares-1.33.1-r0.apk (78150 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/libunistring-1.2-r0.apk (658825 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/libidn2-2.3.7-r0.apk (104385 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/nghttp2-libs-1.62.1-r0.apk (66789 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/libpsl-0.21.5-r1.apk (54682 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/zstd-libs-1.5.6-r0.apk (376935 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/libcurl-8.14.1-r2.apk (330926 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/curl-8.14.1-r2.apk (165822 bytes)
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
  "sha256": "6a993409f31b2e4b8f23ed509373c1db2f6ef44ec994f9876455de436cfaa428",
11a12
> sha256:3deef90cca6c8cb31a71ba2fa0dd01c2779978b647cab53b9f2dae5543c46fd5 ghcr.io/buildwarden/holder:<none>
== native-2: N/dist/warden.exe build --driver podman --dockerfile c1/Dockerfile --output R/out/native-2 c1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: podman for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: b4uvg016
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...
Getting image source signatures
Copying blob sha256:25f1d6b1951ac8eb3740558fe94cb83d377bdadf95fd9f98b50d2e1b96130471
Copying config sha256:bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
Writing manifest to image destination
bf8527eb54c3680e728d5b4b383a8ba730d72dae7236fbc8dff97ed6b224a731
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
fetch https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/APKINDEX.tar.gz
[warden] Executing build...
fetch https://dl-cdn.alpinelinux.org/alpine/v3.20/community/x86_64/APKINDEX.tar.gz
(1/10) Installing ca-certificates (20261020-r0)
(2/10) Installing brotli-libs (1.1.0-r2)
(3/10) Installing c-ares (1.33.1-r0)
(4/10) Installing libunistring (1.2-r0)
(5/10) Installing libidn2 (2.3.7-r0)
(6/10) Installing nghttp2-libs (1.62.1-r0)
(7/10) Installing libpsl (0.21.5-r1)
(8/10) Installing zstd-libs (1.5.6-r0)
(9/10) Installing libcurl (8.14.1-r2)
(10/10) Installing curl (8.14.1-r2)
Executing busybox-1.36.1-r31.trigger
Executing ca-certificates-20261020-r0.trigger
OK: 13 MiB in 24 packages
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/native-2)
exit 0 in 19s
== native-2-inspect: N/dist/warden.exe inspect R/out/native-2
════════════════════════════════════════════════════════════════════════════════
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  oci-image/v1  payload verified
    alpine:3.20 sha256:c64c687cbea9300178b30c95835354e34c4e4febc4badfe27102879de0483b5e (not the payload's own hash: the runtime re-serialized the manifest, or the digest names an index)
════════════════════════════════════════════════════════════════════════════════
✅ ENVIRONMENT alpine:3.20 (13064 bytes)
✅ GET /bootstrap (42 bytes)
✅ GET /build-script (192 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/APKINDEX.tar.gz (473619 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/community/x86_64/APKINDEX.tar.gz (1848338 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/ca-certificates-20261020-r0.apk (133903 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/brotli-libs-1.1.0-r2.apk (416151 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/c-ares-1.33.1-r0.apk (78150 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/libunistring-1.2-r0.apk (658825 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/libidn2-2.3.7-r0.apk (104385 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/nghttp2-libs-1.62.1-r0.apk (66789 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/libpsl-0.21.5-r1.apk (54682 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/zstd-libs-1.5.6-r0.apk (376935 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/libcurl-8.14.1-r2.apk (330926 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.20/main/x86_64/curl-8.14.1-r2.apk (165822 bytes)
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
  "sha256": "6a993409f31b2e4b8f23ed509373c1db2f6ef44ec994f9876455de436cfaa428",
no image added by build 2
published holder here after: exit 0
ghcr.io/buildwarden/holder    <none>                                                            sha256:c0abf7ad061cc7f010650ac3dd39f0abc1e075b595ed6086f5e1f5de294245d3  3deef90cca6c  13 hours ago   1.34 MB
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
exit 0 in 2s
== dev-list: N/dist/warden.exe driver list
NAME           VERSION  RUNS                                                                                                                              FOUND
finch          dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\container-release\dist\warden-driver-finch.exe   beside warden
podman         dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\container-release\dist\warden-driver-podman.exe  beside warden
docker         dev      C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden-driver-container\container-release\dist\warden-driver-docker.exe  beside warden
qemu           dev      (the old copy compiled into warden)                                                                                               linked
vz             -        -                                                                                                                                 not found
hyperv         dev      (the old copy compiled into warden)                                                                                               linked
firecracker    dev      (the old copy compiled into warden)                                                                                               linked
container      -        -                                                                                                                                 not found
warden driver install puts drivers in C:\Users\jeff\AppData\Local\warden\drivers
no driver is named: `warden driver which` shows the one a build would use
exit 0 in 1s

```

## Output: 4-int

```
== int-new-ctrlc
helper exit 0
GenerateConsoleCtrlEvent(CTRL_C_EVENT): 1 The operation completed successfully.
warden exit code 130 after 2.414s (exit status 130); started 18s before the action
driver 66292 alive 15s after warden exit: false
Interrupted, cleaning up... (press ctrl+c again to force)
warden: build interrupted
containers: [] networks: [podman ]
== int-new-kill-driver
helper exit 0
TerminateProcess driver 64640 <nil>
warden exit code 1 after 2.653s (exit status 1); started 17s before the action
driver 64640 alive 15s after warden exit: false
warden: build FAILED
[warden] ERROR: build failed: lost the connection to the relay
containers: [] networks: [podman ]
== int-new-kill-warden
helper exit 0
TerminateProcess warden 64328 <nil>
warden exit code 1 after 4ms (exit status 1); started 17s before the action
driver 57928 alive 15s after warden exit: false
containers: [] networks: [podman ]
== clean-new: N/dist/warden.exe clean --driver podman
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Cleaning up after build j2975aw8 (podman)
Kept the cache (17244 MB, C:\Users\jeff\AppData\Local\warden); --cache removes it
Removed 1 resource(s).
exit 0 in 2s
containers: [] networks: [podman ]
== int-old-ctrlc
helper exit 0
GenerateConsoleCtrlEvent(CTRL_C_EVENT): 1 The operation completed successfully.
warden exit code 130 after 2.891s (exit status 130); started 18s before the action
driver 27700 alive 15s after warden exit: false
Interrupted, cleaning up... (press ctrl+c again to force)
warden: build interrupted
containers: [] networks: [podman ]
== int-old-kill-driver
helper exit 0
TerminateProcess driver 55632 <nil>
warden exit code 1 after 3.036s (exit status 1); started 16s before the action
driver 55632 alive 15s after warden exit: false
warden: build FAILED
[warden] ERROR: build failed: lost the connection to the relay
containers: [] networks: [podman ]
== int-old-kill-warden
helper exit 0
TerminateProcess warden 68404 <nil>
warden exit code 1 after 3ms (exit status 1); started 16s before the action
driver 66508 alive 15s after warden exit: false
containers: [] networks: [podman ]
== clean-old: M/dist/warden.exe clean --driver container --runtime podman
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Cleaning up after build vzk25r2a (container)
Kept the cache (17244 MB, C:\Users\jeff\AppData\Local\warden); --cache removes it
Removed 1 resource(s).
exit 0 in 2s
containers: [] networks: [podman ]
## the old copy
== old-doctor: M/dist/warden.exe doctor --driver container --runtime podman
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 177 to send (31 from the user's ROOT store, 146 from Windows' full list); 375 left out
container runtime: podman
ok
exit 0 in 1s
== old-df: M/dist/warden.exe build --driver container --output R/out/old-df --runtime podman --dockerfile c1/Dockerfile c1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: container for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: c1/Dockerfile (--dockerfile)
[warden] Build ID: hxcr128y
[warden] Building relay from source...
[warden] Pulling image: alpine:3.20
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
OK: 13 MiB in 24 packages
artifact stored: example.html (577 bytes)
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/old-df)
exit 0 in 19s
  "name": "container",
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\buildwarden\\buildwarden\\container-release\\dist\\warden-driver-container.exe",
  "found": "beside-warden",
== old-inspect: M/dist/warden.exe inspect R/out/old-df
  SIGNATURES: ✅ All 66 signatures valid
  COMPLETENESS: ✅ All channels closed
exit 0 in 0s
== old-noruntime: M/dist/warden.exe build --driver container --output R/out/old-noruntime --dockerfile df/Dockerfile df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: container for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile)
[warden] Build ID: gffg13p9
[warden] Building relay from source...
[warden] Pulling image: alpine:3.20
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
small build ran
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/old-noruntime)
exit 0 in 19s
== old-si: M/dist/warden.exe build --driver container --output R/out/old-si --runtime podman --script si/build.sh --image alpine:3.20 si
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: container for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script si/build.sh in alpine:3.20 (--script, --image)
[warden] Build ID: 07nbf5ts
[warden] Building relay from source...
[warden] Pulling image: alpine:3.20
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
script build ran in 3.20.10
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/old-si)
exit 0 in 18s
== old-norelay: M/dist/warden.exe build --driver container --output R/out/old-norelay --runtime podman --dockerfile df/Dockerfile df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: container for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile)
[warden] Build ID: 8da7hn9g
[warden] Using relay image: localhost/r31-no-such-relay:v0
Error: unable to copy from source docker://localhost/r31-no-such-relay:v0: initializing source docker://localhost/r31-no-such-relay:v0: pinging container registry localhost: Get "https://localhost/v2/": dial tcp 127.0.0.1:443: connect: connection refused
[warden] Tearing down environment...
[warden] driver container: error pulling image localhost/r31-no-such-relay:v0: exit status 125
warden: build FAILED
[warden] ERROR: driver "container" (C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden\container-release\dist\warden-driver-container.exe): error pulling image localhost/r31-no-such-relay:v0: exit status 125
  The driver's last output:
    [warden] Build ID: 8da7hn9g
    [warden] Using relay image: localhost/r31-no-such-relay:v0
    Trying to pull localhost/r31-no-such-relay:v0...
    Error: unable to copy from source docker://localhost/r31-no-such-relay:v0: initializing source docker://localhost/r31-no-such-relay:v0: pinging container registry localhost: Get "https://localhost/v2/": dial tcp 127.0.0.1:443: connect: connection refused
    [warden] Tearing down environment...
    [warden] driver container: error pulling image localhost/r31-no-such-relay:v0: exit status 125

  This is a bug in the driver "container" (C:\Users\jeff\buildwarden-loop\.scratch\buildwarden\buildwarden\container-release\dist\warden-driver-container.exe) version dev; report it at https://github.com/buildwarden/buildwarden/issues/new

exit 1 in 5s
== old-unused: M/dist/warden.exe build --driver container --output R/out/old-unused --runtime podman --dockerfile df/Dockerfile df
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: container for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] input: df/Dockerfile (--dockerfile; not used: WARDEN_IMAGE)
[warden] Build ID: o6nuxx4y
[warden] Building relay from source...
[warden] Pulling image: alpine:3.20
[warden] Allocating network...
[warden] Starting relay...
[warden] Starting build container...
[warden] Executing build...
small build ran
[warden] Tearing down environment...
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/old-unused)
exit 0 in 18s
== old-sonly: M/dist/warden.exe build --driver container --output R/out/old-sonly --runtime podman --script si/build.sh si
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: container for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] ERROR: si/build.sh (--script) needs an image to run in container:linux/amd64
  To fix: name one with it, as --image alpine:3.21
exit 1 in 1s
== old-ionly: M/dist/warden.exe build --driver container --output R/out/old-ionly --runtime podman --image alpine:3.20 si
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: container for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] ERROR: --image names an image, and --script names no script to run in it
  To fix: give --script too, or drop --image
exit 1 in 0s
== old-none: M/dist/warden.exe build --driver container --output R/out/old-none --runtime podman
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: container for container:linux/amd64 (driver: --driver; guest: the driver's first)
[warden] ERROR: nothing names what to build in container:linux/amd64
  To fix: name a Containerfile with --dockerfile, WARDEN_DOCKERFILE, or dockerfile in [build], [build.guest.linux] or [build.driver.container] of warden.toml; or a script and its image, as --script build.sh --image alpine:3.21
exit 1 in 0s
no output directory old-sonly
no output directory old-ionly
no output directory old-none
containers: [] networks: [podman ]
## clean beside running builds of both
both running: 1 1
warden-relay-7uoedasc localhost/warden-relay-image:a05312d595c20d7135cec6c386744c4750a2d3a96e6760ffcd37d8368ddfeea0
warden-holder-7uoedasc localhost/warden-holder:b1680361a7f27256
warden-build-7uoedasc docker.io/library/alpine:3.20
warden-relay-p4kq320o localhost/warden-relay:p4kq320o
warden-holder-p4kq320o localhost/warden-holder:6518d0926cd04e50
warden-build-p4kq320o docker.io/library/alpine:3.20
== clean-old-beside: M/dist/warden.exe clean --driver container --runtime podman
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (17244 MB, C:\Users\jeff\AppData\Local\warden); --cache removes it
Nothing to clean.
exit 0 in 2s
== clean-new-beside: N/dist/warden.exe clean --driver podman
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (17244 MB, C:\Users\jeff\AppData\Local\warden); --cache removes it
Nothing to clean.
exit 0 in 1s
after both cleans:
warden-relay-7uoedasc localhost/warden-relay-image:a05312d595c20d7135cec6c386744c4750a2d3a96e6760ffcd37d8368ddfeea0
warden-holder-7uoedasc localhost/warden-holder:b1680361a7f27256
warden-build-7uoedasc docker.io/library/alpine:3.20
warden-relay-p4kq320o localhost/warden-relay:p4kq320o
warden-holder-p4kq320o localhost/warden-holder:6518d0926cd04e50
warden-build-p4kq320o docker.io/library/alpine:3.20
still running: 2
new build exit 0
old build exit 0
finished-long-step
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/both-new)
finished-long-step
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r31/out/both-old)
containers: [] networks: [podman ]

```

## Output: 5-conf-podman

```
$ make driver-conformance RUNTIME=podman DRIVER_CONFORMANCE_FLAGS=--base-image alpine:3.20 --skip shell
Mon Dec 28 17:23:10 UTC 2026
go build -o dist/driver-conformance.exe \
	github.com/buildwarden/buildwarden/conformance/driver/cmd/driver-conformance
dist/driver-conformance.exe --driver dist/warden-driver-podman.exe --base-image alpine:3.20 --skip shell
run: qualification; guests linux
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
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
ok   lifecycle[linux]: diagnostics (DRV-45)
ok   lifecycle[linux]: two at once (DRV-45)
ok   lifecycle[linux]: clean (DRV-27, DRV-55, DRV-58)
skip lifecycle[linux]: keep (DRV-24, DRV-49): capabilities.keep is none
skip lifecycle[linux]: shell (DRV-28, DRV-53, DRV-65, DRV-66): skipped with --skip
ok   lifecycle[linux]: exited (DRV-48)
ok   lifecycle[linux]: doctor (DRV-25)
guest linux: pass (skipped with --skip: shell)
exit 0
Mon Dec 28 17:29:44 UTC 2026
containers: [] networks: [podman ]

```

## Output: 5-build-link

```
$ make build-link RUNTIME=podman
Mon Dec 28 17:29:45 UTC 2026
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
dist/build-link-cases.exe -runtime "podman" -out ""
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
evidence: dist\build-link\20261228T172949Z
exit 0
Mon Dec 28 17:36:55 UTC 2026
containers: [] networks: [podman ]

```

## Output: 5-conf-old

```
$ make driver-conformance DRIVER=C:/Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden/container-release/dist/warden-driver-container.exe DRIVER_CONFORMANCE_FLAGS=--driver-arg --runtime=podman --base-image alpine:3.20 --skip shell
Mon Dec 28 17:36:56 UTC 2026
go build -o dist/driver-conformance.exe \
	github.com/buildwarden/buildwarden/conformance/driver/cmd/driver-conformance
dist/driver-conformance.exe --driver C:/Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden/container-release/dist/warden-driver-container.exe --driver-arg --runtime=podman --base-image alpine:3.20 --skip shell
run: qualification; guests linux
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
skip static: relay shapes (DRV-71): the driver declares no compatible entry
skip static: relay VM keys together (DRV-72): the driver lists neither key
ok   static: undeclared argument (DRV-C2, DRV-30, DRV-68)
ok   static: only the named file (DRV-C3)
ok   static: tables it does not own (DRV-C4, DRV-C5)
ok   static: config file and key refused (DRV-C6, DRV-C7, DRV-68)
skip static: relay keys refused (DRV-C13, DRV-C14, DRV-C15, DRV-C16, DRV-C7): the driver lists none of the relay's keys
ok   static: a listed key in another letter case (DRV-C12, DRV-C7)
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
ok   lifecycle[linux]: probe (DRV-30, DRV-32, DRV-33, DRV-84)
ok   lifecycle[linux]: sequence (DRV-16, DRV-20, DRV-39, DRV-42, DRV-44, DRV-45, DRV-46, DRV-47, DRV-49)
ok   lifecycle[linux]: success (DRV-14, DRV-15, DRV-43, DRV-45)
ok   lifecycle[linux]: inputs (DRV-45)
ok   lifecycle[linux]: failure (DRV-45)
FAIL lifecycle[linux]: stop (DRV-24, DRV-49): after environment: waiting for relay-started: no message within 1m0s; its log:
[warden] Build ID: gaziv610
[warden] Building relay from source...
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...

FAIL lifecycle[linux]: end of input (DRV-50, DRV-51): after relay: waiting for relay-started: no message within 1m0s; its log:
[warden] Build ID: 5dufwf1s
[warden] Building relay from source...
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...

FAIL lifecycle[linux]: orphaned (DRV-51): after relay: waiting for relay-started: no message within 1m0s; its log:
[warden] Build ID: y9xt092m
[warden] Building relay from source...
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...

FAIL lifecycle[linux]: kill (DRV-24, DRV-61, DRV-C10): after relay: waiting for relay-started: no message within 1m0s; its log:
[warden] Build ID: ti0tbdwr
[warden] Building relay from source...
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...

ok   lifecycle[linux]: reap (DRV-24)
FAIL lifecycle[linux]: diagnostics (DRV-45): waiting for relay-started: no message within 1m0s; its log:
[warden] Build ID: kimadcm6
[warden] Building relay from source...
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...

FAIL lifecycle[linux]: two at once (DRV-45): waiting for relay-started: no message within 1m0s; its log:
[warden] Build ID: 1evffvpe
[warden] Building relay from source...
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...

FAIL lifecycle[linux]: clean (DRV-27, DRV-55, DRV-58): waiting for relay-started: no message within 1m0s; its log:
[warden] Build ID: x5hqp2lk
[warden] Building relay from source...
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...

skip lifecycle[linux]: keep (DRV-24, DRV-49): capabilities.keep is none
skip lifecycle[linux]: shell (DRV-28, DRV-53, DRV-65, DRV-66): skipped with --skip
FAIL lifecycle[linux]: exited (DRV-48): waiting for relay-started: no message within 1m0s; its log:
[warden] Build ID: zsgmkvwh
[warden] Building relay from source...
[warden] Pulling image: alpine:3.20
Trying to pull docker.io/library/alpine:3.20...

ok   lifecycle[linux]: doctor (DRV-25)
guest linux: fail
make: *** [Makefile:79: driver-conformance] Error 1
exit 2
Mon Dec 28 17:48:07 UTC 2026
containers: [] networks: [podman ]

```

## Output: the Docker Hub limit

```
time="2026-12-28T09:48:35-08:00" level=debug msg="Too many requests to https://registry-1.docker.io/v2/library/alpine/manifests/3.20: sleeping for 2.000000 seconds before next attempt"
time="2026-12-28T09:48:37-08:00" level=debug msg="Too many requests to https://registry-1.docker.io/v2/library/alpine/manifests/3.20: sleeping for 4.000000 seconds before next attempt"
time="2026-12-28T09:48:42-08:00" level=debug msg="Too many requests to https://registry-1.docker.io/v2/library/alpine/manifests/3.20: sleeping for 8.000000 seconds before next attempt"
time="2026-12-28T09:48:50-08:00" level=debug msg="Too many requests to https://registry-1.docker.io/v2/library/alpine/manifests/3.20: sleeping for 16.000000 seconds before next attempt"
time="2026-12-28T09:49:06-08:00" level=debug msg="Accessing \"docker.io/library/alpine:3.20\" failed: reading manifest 3.20 in docker.io/library/alpine: toomanyrequests: You have reached your unauthenticated pull rate limit. Sign in for a higher limit: https:/
```

## Output: podman asking ghcr.io

```
create: 0 requests
pull:
time="2026-12-28T09:48:18-08:00" level=debug msg="GET https://ghcr.io/v2/"
time="2026-12-28T09:48:18-08:00" level=debug msg="GET https://ghcr.io/token?scope=repository%3Abuildwarden%2Fholder%3Apull&service=ghcr.io"
time="2026-12-28T09:48:18-08:00" level=debug msg="GET https://ghcr.io/v2/buildwarden/holder/manifests/sha256:c0abf7ad061cc7f010650ac3dd39f0abc1e075b595ed6086f5e1f5de294245d3"
time="2026-12-28T09:48:18-08:00" level=debug msg="GET https://ghcr.io/v2/buildwarden/holder/manifests/sha256:d1e9e766f42dbd74ee925a24687f60e00104e18f7b1a8c1f0f1d8738b9ab9dfa"
time="2026-12-28T09:48:18-08:00" level=debug msg="GET https://ghcr.io/v2/buildwarden/holder/blobs/sha256:3deef90cca6c8cb31a71ba2fa0dd01c2779978b647cab53b9f2dae5543c46fd5"
```
