# executor-initialize-conformance: validate/macos-vz at buildwarden 75a13f36e242

Session `macbook.attended-20261230T014242Z`, 2026-12-30 01:42 to 01:50Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple
M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached and clean at the pushed heads, which had not moved at the end:

- buildwarden `75a13f36e242936eb556d63e86182ed046836bf6` (PR 226)
- buildwarden-driver-vz `47b73772a4a4ddba223882fac0770834674a7b9e` (PR 9)
- buildwarden-specs `5c258e76d5cc5e2d4dbaff53ab2f5a79bc51ef64` (PR 37): no case of the design runs in it here

No sudo, no setting changed on the Mac.

## Result: **fail**, on case 3

| Case | Result | Seen |
|---|---|---|
| 1. `make build`, `make test`, `make lint` in buildwarden-driver-vz | pass | each exit 0 |
| 2. The new boot script with the agent the driver carries | pass | exit 0, 11 signatures valid, HTTPS by curl. That agent logs `keychain add failed (expected): exit status 1` and goes on |
| 3. The new boot script with this item's agent | **fail** | twice, exit 1, on a clone each: the agent stops at the keychain step and the script never runs |
| 4. The same with the trust step made to fail | no proof of its own | the build stops and names the step, exit 1, but with case 3's own error: the damaged keychain it was given was not what stopped it |

The line of case 3, the same in all three builds:

```
warden-io: setup: CA install: security add-trusted-cert: exit status 1: SecTrustSettingsSetTrustSettings: The authorization was denied since no user interaction was possible. (and security authorizationdb: exit status 255: NO (-60005)); security authorizationdb: putting com.apple.trust-settings.admin back: exit status 255: NO (-60005)
```

No resolver file, `resolv.conf` or DNS step stopped the agent: it got past them, to the certificate.

### Why, as the guest's own tools say it

A build under the old agent, which goes on, ran the commands one by one as root (macOS 27.2.1, 26B131, System Integrity Protection on):

- `security authorizationdb read com.apple.trust-settings.admin` works. The right's rule is `entitled` or `authenticate-admin`.
- `security authorizationdb write com.apple.trust-settings.admin allow`: `NO (-60005)`, exit 255. Writing back what was read: the same.
  The system's log: `AuthorizationRightSet not allowed to update right com.apple.trust-settings.admin. (denied)`, although the general
  rule for changing a right, `config.modify.`, has `is-root` in it. So this macOS refuses root that one change, and the agent's plan rests on it.
- `add-trusted-cert` then needs a dialog: `interaction not allowed (session has no ui access)`.

### What that means in today's builds

After the old agent's failed step the relay's certificate **is in** the System keychain, but `dump-trust-settings -d` says
`No Trust Settings were found`. With the certificate variables unset:

- `nscurl`, which uses the system's trust, refuses the relay: `NSURLErrorDomain Code=-1202 "The certificate for this server is invalid..."`.
- `curl` passes (http 200), as `/etc/ssl/cert.pem` holds the certificate too.

So a program that asks macOS itself about a certificate cannot reach an HTTPS server in a vz build today.

Nothing was worked around and no other way was tried: the design gives that choice to Jeff. One command of the probe has no result: its own
copy of the certificate was asked for under a wrong address, so its `add-trusted-cert` and `verify-cert` had no file. The agent's error line and the
system's log show the real attempt.

After the round: no driver process, work directory or attached disk; the clones are removed, and `image verify` finds the prepared images ok.

Cases 2 and 3:

```
Wed Dec 30 01:45:17 UTC 2026
77af4f8b24383ca97094a78dff4205455037ccf97f0deddfc7c6ec72d7339a6c  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden
6ee1bc416a531b1fce327ded1c8a39c9b76f901f233d6acdde9e395f5418d653  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  warden-io-pin
5e7737b0c5cc7f315ca7264e7f271066fb4b09bc01120d5b73d900b3bed99b8d  warden-io-branch
a54a05204443bf5078be2a226c3dcaea07697089324fd0911e42d69772c78577  warden-boot
######## case 2: new boot script, the agent the driver carries
attach: exit 0
before: e12a522f2c2694db exec "$AGENT" initialize --gateway="$GW" --ip="$SELF"
copy: exit 0
after:  e12a522f2c2694db exec "$AGENT" initialize --gateway="$GW"
"disk4" ejected.
build exit 0 in 35s
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: --driver; guest: the driver's first)
[warden] hashing disk.img (64.0 GiB, first use or changed)...
[warden] hashing aux-storage (32.0 MiB, first use or changed)...
[warden] hashing hardware-model (132 B, first use or changed)...
[warden] hashing machine-id (60 B, first use or changed)...
27.2.1
root
boot script's start of the agent: exec "$AGENT" initialize --gateway="$GW"
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  /usr/local/bin/warden-io
https by curl: ok
--- agent's log
Tue Dec 29 17:46:05 PST 2026: launching warden-io initialize (gateway=100.127.255.253)
Wed Nov 11 10:17:19 PST 2026: launching warden-io initialize (gateway=192.168.64.1)
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  /usr/local/bin/warden-io
warden-io: applying baseline (trust append)
warden-io: configuring network
warden-io: fetching build script
warden-io: installing CA
warden-io: keychain add failed (expected): exit status 1
warden-io: running build.sh
warden-io: waiting for relay
case script ends
warden: build SUCCEEDED (output: <round>/out/c2)
✅ GET https://example.com/ (577 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed

######## case 3: new boot script, this item's agent
attach: exit 0
before: e12a522f2c2694db exec "$AGENT" initialize --gateway="$GW" --ip="$SELF"
copy: exit 0
after:  5e7737b0c5cc7f31 exec "$AGENT" initialize --gateway="$GW"
"disk4" ejected.
build exit 1 in 34s
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: --driver; guest: the driver's first)
[warden] hashing disk.img (64.0 GiB, first use or changed)...
[warden] hashing aux-storage (32.0 MiB, first use or changed)...
[warden] hashing hardware-model (132 B, first use or changed)...
[warden] hashing machine-id (60 B, first use or changed)...
warden-io: setup: CA install: security add-trusted-cert: exit status 1: SecTrustSettingsSetTrustSettings: The authorization was denied since no user interaction was possible. (and security authorizationdb: exit status 255: NO (-60005)); security authorizationdb: putting com.apple.trust-settings.admin back: exit status 255: NO (-60005)
warden: build FAILED (exit code 1)
  SIGNATURES: ✅ All 5 signatures valid
  COMPLETENESS: ✅ All channels closed

driver processes: 0; work directories: 0; disks attached: 0
Wed Dec 30 01:46:43 UTC 2026
```

Case 3 again, case 4, and the probe:

```
Wed Dec 30 01:47:04 UTC 2026
77af4f8b24383ca97094a78dff4205455037ccf97f0deddfc7c6ec72d7339a6c  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden
6ee1bc416a531b1fce327ded1c8a39c9b76f901f233d6acdde9e395f5418d653  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance/dist/warden-driver-vz
e12a522f2c2694db25e6c74fc1904f2cf660dd6854d0bc30ab1eeb9ca33c8d5f  warden-io-pin
5e7737b0c5cc7f315ca7264e7f271066fb4b09bc01120d5b73d900b3bed99b8d  warden-io-branch
a54a05204443bf5078be2a226c3dcaea07697089324fd0911e42d69772c78577  warden-boot
######## case 3 again
build exit 1 in 34s
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: --driver; guest: the driver's first)
[warden] hashing disk.img (64.0 GiB, first use or changed)...
[warden] hashing aux-storage (32.0 MiB, first use or changed)...
[warden] hashing hardware-model (132 B, first use or changed)...
[warden] hashing machine-id (60 B, first use or changed)...
warden-io: setup: CA install: security add-trusted-cert: exit status 1: SecTrustSettingsSetTrustSettings: The authorization was denied since no user interaction was possible. (and security authorizationdb: exit status 255: NO (-60005)); security authorizationdb: putting com.apple.trust-settings.admin back: exit status 255: NO (-60005)
warden: build FAILED (exit code 1)
  SIGNATURES: ✅ All 5 signatures valid
  COMPLETENESS: ✅ All channels closed

######## case 4a: as case 3, the System keychain no keychain
attach: exit 0
before: e12a522f2c2694db exec "$AGENT" initialize --gateway="$GW" --ip="$SELF"
copy: exit 0
after:  5e7737b0c5cc7f31 exec "$AGENT" initialize --gateway="$GW"
-rw-r--r--  1 jeff  staff  37632 Nov 11 10:17 ~/.cache/eic-clones/mnt/Data/Library/Keychains/System.keychain
keychain damaged: exit 0
"disk4" ejected.
build exit 1 in 34s
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: --driver; guest: the driver's first)
[warden] hashing disk.img (64.0 GiB, first use or changed)...
[warden] hashing aux-storage (32.0 MiB, first use or changed)...
[warden] hashing hardware-model (132 B, first use or changed)...
[warden] hashing machine-id (60 B, first use or changed)...
warden-io: setup: CA install: security add-trusted-cert: exit status 1: SecTrustSettingsSetTrustSettings: The authorization was denied since no user interaction was possible. (and security authorizationdb: exit status 255: NO (-60005)); security authorizationdb: putting com.apple.trust-settings.admin back: exit status 255: NO (-60005)
warden: build FAILED (exit code 1)
  SIGNATURES: ✅ All 5 signatures valid
  COMPLETENESS: ✅ All channels closed

######## what security prints, in case 2 guest
build exit 0 in 36s
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: vz for vm:darwin/arm64 (driver: --driver; guest: the driver's first)
[warden] hashing disk.img (64.0 GiB, first use or changed)...
[warden] hashing aux-storage (32.0 MiB, first use or changed)...
[warden] hashing hardware-model (132 B, first use or changed)...
[warden] hashing machine-id (60 B, first use or changed)...
ProductName:		macOS
ProductVersion:		27.2.1
BuildVersion:		26B131
uid=0(root) gid=0(wheel) groups=0(wheel),1(daemon),2(kmem),3(sys),4(tty),5(operator),8(procview),9(procmod),12(everyone),20(staff),29(certusers),61(localaccounts),80(admin),33(_appstore),98(_lpadmin),100(_lpoperator),204(_developer),250(_analyticsusers),395(com.apple.access_ftp),398(com.apple.access_screensharing),399(com.apple.access_ssh),400(com.apple.access_remote_ae)
System Integrity Protection status: enabled.
System
0
read com.apple.trust-settings.admin: exit 0: YES (0)
<plist version="1.0">
<dict>
	<key>class</key>
	<string>rule</string>
	<key>comment</key>
	<string>For modifying Trust Settings in the Admin domain. Requires entitlement or admin authentication.</string>
	<key>created</key>
	<real>816113830.75451005</real>
	<key>k-of-n</key>
	<integer>1</integer>
	<key>modified</key>
	<real>816113830.75451005</real>
	<key>rule</key>
	<array>
		<string>entitled</string>
		<string>authenticate-admin</string>
	</array>
	<key>version</key>
	<integer>1</integer>
</dict>
</plist>
$ security authorizationdb write com.apple.trust-settings.admin allow
NO (-60005)
exit 255
$ security authorizationdb write com.apple.trust-settings.admin < what was read
NO (-60005)
exit 255
--- the rights that guard a change of a right
[config.modify.]
<plist version="1.0">
<dict>
	<key>class</key>
	<string>rule</string>
	<key>comment</key>
	<string>Wildcard right for modifying rights.  Admins are allowed to modify any (non-wildcard) rights.  Root does not require authentication.</string>
	<key>created</key>
	<real>816113830.75451005</real>
	<key>k-of-n</key>
	<integer>1</integer>
	<key>modified</key>
	<real>816113830.75451005</real>
	<key>rule</key>
	<array>
		<string>is-root</string>
		<string>authenticate-admin</string>
	</array>
	<key>version</key>
	<integer>0</integer>
</dict>
</plist>
YES (0)
[config.add.]
<plist version="1.0">
<dict>
	<key>class</key>
	<string>allow</string>
	<key>comment</key>
	<string>Wildcard right for adding rights.  Anyone is allowed to add any (non-wildcard) rights.</string>
	<key>created</key>
	<real>816113830.75451005</real>
	<key>modified</key>
	<real>816113830.75451005</real>
	<key>version</key>
	<integer>0</integer>
</dict>
</plist>
YES (0)
[is-root]
<plist version="1.0">
<dict>
	<key>allow-root</key>
	<true/>
	<key>authenticate-user</key>
	<false/>
	<key>class</key>
	<string>user</string>
	<key>comment</key>
	<string>Verify that the process that created this AuthorizationRef is running as root.</string>
	<key>created</key>
	<real>816113830.75451005</real>
	<key>modified</key>
	<real>816113830.75451005</real>
	<key>session-owner</key>
	<false/>
	<key>shared</key>
	<false/>
	<key>timeout</key>
	<integer>2147483647</integer>
	<key>tries</key>
	<integer>10000</integer>
	<key>version</key>
	<integer>0</integer>
</dict>
</plist>
YES (0)
curl: (22) The requested URL returned error: 404
curl: (22) The requested URL returned error: 404
head: /tmp/ca.pem: No such file or directory
$ security add-trusted-cert -d -r trustRoot -k /Library/Keychains/System.keychain /tmp/ca.pem
Error reading file /tmp/ca.pem
***Error reading file /tmp/ca.pem
exit 1
--- is the certificate in the keychain all the same, and trusted?
    "labl"<blob>="BuildWarden Ephemeral CA"
$ security dump-trust-settings -d
SecTrustSettingsCopyCertificates: No Trust Settings were found.
exit 1
$ security verify-cert -c /tmp/ca.pem
***Error reading file /tmp/ca.pem
exit 1
--- what goes through the system's trust today
nscurl exit 0
Load failed with error: Error Domain=NSURLErrorDomain Code=-1202 "The certificate for this server is invalid. You might be connecting to a server that is pretending to be “example.com” which could put your confidential information at risk." UserInfo={NSLocalizedRecoverySuggestion=Would you like to connect to the server anyway?, _kCFStreamErrorDomainKey=3, NSErrorPeerCertificateChainKey=(
    "<cert(0x100c3b3b0) s: example.com i: BuildWarden Ephemeral CA>",
    "<cert(0x7676db8000) s: BuildWarden Ephemeral CA i: BuildWarden Ephemeral CA>"
), NSErrorClientCertificateStateKey=0, NSErrorFailingURLKey=https://example.com/, NSErrorFailingURLStringKey=https://example.com/, NSUnderlyingError=0x7
curl, no variable: http 200
exit 0
--- the system's log of the refusal
2026-12-29 17:48:44.150 Df authd[206:42b] [com.apple.Authorization:authd] Failed to determine preboot state for <DADisk 0x75fb02e5e0 [0x1ebb9cfc8]>{id = /dev/disk0}: The given disk is not an APFS Volume
2026-12-29 17:48:44.150 Df authd[206:42b] [com.apple.Authorization:authd] Failed to determine preboot state for <DADisk 0x75fb02e640 [0x1ebb9cfc8]>{id = /dev/disk0s1}: The given disk is not an APFS Volume
2026-12-29 17:48:44.150 Df authd[206:42b] [com.apple.Authorization:authd] Failed to determine preboot state for <DADisk 0x75fb02e610 [0x1ebb9cfc8]>{id = /dev/disk0s2}: The given disk is not an APFS Volume
2026-12-29 17:48:44.151 Df authd[206:42b] [com.apple.Authorization:authd] Failed to determine preboot state for <DADisk 0x75fb02e670 [0x1ebb9cfc8]>{id = /dev/disk0s3}: The given disk is not an APFS Volume
2026-12-29 17:48:44.151 Df authd[206:42b] [com.apple.Authorization:authd] Failed to determine preboot state for <DADisk 0x75fb02e5b0 [0x1ebb9cfc8]>{id = /dev/disk3}: The given disk is not an APFS Volume
2026-12-29 17:48:44.681 E  authd[206:42b] [com.apple.Authorization:authd] Failed to load DiskToken from /System/Volumes/Preboot/414285FE-E1C9-4C9F-A86B-20CB6785EF94/var/db/secureaccesstoken.plist
2026-12-29 17:48:47.774 E  authd[206:42b] [com.apple.Authorization:authd] Sandbox denied authorizing right 'com.apple.ServiceManagement.daemons.modify' by client '/System/Library/Frameworks/CoreMediaIO.framework/Versions/A/Resources/com.apple.cmio.registerassistantservice' [135] (engine 5)
2026-12-29 17:48:49.699 Df authd[206:46a] [com.apple.Authorization:authd] Succeeded authorizing right 'com.apple.trust-settings.admin' by client '/usr/bin/security' [356] for authorization created by '/usr/bin/security' [356] (13,0) (engine 7)
2026-12-29 17:48:49.705 E  authd[206:46a] [com.apple.Authorization:authd] Fatal: interaction not allowed (session has no ui access) (engine 8)
2026-12-29 17:48:49.705 Df authd[206:46a] [com.apple.Authorization:authd] Failed to authorize right 'com.apple.trust-settings.admin' by client '/usr/libexec/trustd' [156] for authorization created by '/usr/bin/security' [356] (3,0) (-60007) (engine 8)
2026-12-29 17:48:49.705 E  authd[206:46a] [com.apple.Authorization:authd] copy_rights: authorization failed
2026-12-29 17:48:49.810 E  authd[206:42f] [com.apple.Authorization:authd] server: AuthorizationRightSet not allowed to update right com.apple.trust-settings.admin. (denied)
2026-12-29 17:48:49.821 E  authd[206:42b] [com.apple.Authorization:authd] server: AuthorizationRightSet not allowed to update right com.apple.trust-settings.admin. (denied)
probe ends
warden: build SUCCEEDED (output: <round>/out/probe)
✅ GET https://example.net/ (577 bytes)
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed

driver processes: 0; work directories: 0; disks attached: 0
Wed Dec 30 01:48:51 UTC 2026
```

The scripts:

`cases.sh`:

```sh
#!/bin/bash
# executor-initialize-conformance, macos-vz cases 2 to 4: clones of the active image, no sudo, from the shell.
cd "$(dirname "$0")" || exit 1
L=$PWD; J=~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/executor-initialize-conformance; A=$HOME/.cache/warden/images/$(cat $HOME/.cache/warden/images/active); C=$HOME/.cache/eic-clones
unset WARDEN_REGISTRIES WARDEN_CONFIG WARDEN_DRIVER WARDEN_DRIVER_DIR; export WARDEN_DRIVER_INSTALL=never PATH=/usr/local/bin:/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin
mkdir -p out logs "$C/mnt"
clone() { # name agent [what to break]
  cp -cR "$A" "$C/$1" || return 1
  hdiutil attach -nobrowse -mountroot "$C/mnt" "$C/$1/disk.img" > logs/$1-attach.txt 2>&1; echo "attach: exit $?"
  dev=$(awk '/GUID_partition_scheme/{print $1; exit}' logs/$1-attach.txt); D=$(mount | sed -n "s#^/dev/disk[0-9s]* on \($C/mnt/Data\) (.*#\1#p" | head -1); [ -n "$D" ] || { echo "no Data volume"; hdiutil detach "$dev"; return 1; }
  echo "before: $(shasum -a 256 "$D/usr/local/bin/warden-io" | cut -c1-16) $(grep '^exec "$AGENT"' "$D/usr/local/bin/warden-boot")"
  cat "$2" > "$D/usr/local/bin/warden-io" && cat warden-boot > "$D/usr/local/bin/warden-boot"; echo "copy: exit $?"
  echo "after:  $(shasum -a 256 "$D/usr/local/bin/warden-io" | cut -c1-16) $(grep '^exec "$AGENT"' "$D/usr/local/bin/warden-boot")"
  case "$3" in
  keychain) ls -l "$D/Library/Keychains/System.keychain"; echo "this is no keychain" > "$D/Library/Keychains/System.keychain"; echo "keychain damaged: exit $?";;
  certpem) ls -l "$D/private/etc/ssl/cert.pem"; chflags uchg "$D/private/etc/ssl/cert.pem"; echo "cert.pem made immutable: exit $?";;
  esac
  hdiutil detach "$dev" 2>&1 | grep -v deprecated
}
b() { # name script
  t=$(date +%s); "$J/dist/warden" --color never build --driver vz --image "$C/$1/disk.img" --script "$L/$2" -o "$L/out/$1" > logs/$1.log 2>&1; echo "build exit $? in $(($(date +%s)-t))s"; cat logs/$1.log
  "$J/dist/warden" --color never inspect "out/$1" 2>&1 | grep -E 'SIGNATURES|COMPLETENESS|GET https|exit'
}
run() { case "$1" in
  c2) echo "######## case 2: new boot script, the agent the driver carries"; clone c2 warden-io-pin; b c2 w2.sh;;
  c3) echo "######## case 3: new boot script, this item's agent"; clone c3 warden-io-branch; b c3 w3.sh;;
  c3b) echo "######## case 3 again"; rm -rf out/c3b; cp -cR "$C/c3" "$C/c3b"; b c3b w3.sh;;
  probe) echo "######## what security prints, in case 2 guest"; cp -cR "$C/c2" "$C/probe"; b probe probe.sh;;
  c4k) echo "######## case 4a: as case 3, the System keychain no keychain"; clone c4k warden-io-branch keychain; b c4k w4.sh;;
  c4p) echo "######## case 4b: as case 3, /etc/ssl/cert.pem immutable"; clone c4p warden-io-branch certpem; b c4p w4.sh;;
  esac; echo; }
date -u; shasum -a 256 "$J/dist/warden" "$J/dist/warden-driver-vz" warden-io-pin warden-io-branch warden-boot
for c in "$@"; do run $c; done
echo "driver processes: $(ps -A -o args | grep -c '[w]arden-driver-vz run'); work directories: $(ls "${TMPDIR%/}" | grep -c '^warden-vz-'); disks attached: $(hdiutil info | grep -c eic-clones)"; date -u
```

`w2.sh`:

```sh
#!/bin/bash
set -e
sw_vers -productVersion; whoami
echo "boot script's start of the agent: $(grep '^exec "\$AGENT"' /usr/local/bin/warden-boot)"; shasum -a 256 /usr/local/bin/warden-io
curl -fsS -o /dev/null https://example.com/ && echo "https by curl: ok"
echo "--- agent's log"; grep -h 'warden-io' /var/log/warden-boot.log /var/log/warden-agent.log | sort -u
echo "case script ends"
```

`w3.sh`:

```sh
#!/bin/bash
sw_vers -productVersion; whoami
echo "boot script's start of the agent: $(grep '^exec "\$AGENT"' /usr/local/bin/warden-boot)"; shasum -a 256 /usr/local/bin/warden-io
echo "--- variables that name a certificate file, before: $(env | grep -E 'cert\.pem|certs' | cut -d= -f1 | tr '\n' ' ')"
for v in $(env | grep -E 'cert\.pem|certs' | cut -d= -f1); do unset "$v"; done
echo "--- and after: $(env | grep -c -E 'cert\.pem|certs')"
fail=0
echo "--- nscurl, through the system's trust alone"
nscurl --version 2>&1 | head -1
nscurl https://example.com/ > /tmp/n.out 2>&1; e=$?; echo "nscurl exit $e, $(wc -c < /tmp/n.out | tr -d ' ') bytes, title: $(grep -o '<title>[^<]*' /tmp/n.out | head -1)"; [ $e = 0 ] && grep -q '<title>' /tmp/n.out || { fail=1; head -c 1500 /tmp/n.out; }
echo "--- the same without /etc/ssl/cert.pem's copy"
mv /etc/ssl/cert.pem /etc/ssl/cert.pem.aside
nscurl https://example.org/ > /tmp/n2.out 2>&1; e=$?; echo "nscurl exit $e, title: $(grep -o '<title>[^<]*' /tmp/n2.out | head -1)"; [ $e = 0 ] && grep -q '<title>' /tmp/n2.out || fail=1
curl -sS -o /dev/null -w 'curl http %{http_code}\n' https://example.net/ 2>&1; echo "curl exit $?"
mv /etc/ssl/cert.pem.aside /etc/ssl/cert.pem
echo "--- the keychain and its trust setting"
security find-certificate -a /Library/Keychains/System.keychain | grep -E '"labl"'
security dump-trust-settings -d 2>&1 | head -20
echo "--- the certificate the server's chain ends in, by security verify-cert"
curl -fsS http://artifacts/ca -o /tmp/ca.pem 2>&1 || curl -fsS http://artifacts/ca.crt -o /tmp/ca.pem 2>&1; head -1 /tmp/ca.pem; security verify-cert -c /tmp/ca.pem 2>&1
echo "--- the right, put back"
security authorizationdb read com.apple.trust-settings.admin 2>&1 | grep -vE 'xml|DOCTYPE'
ls -l /tmp/warden-ca.pem 2>&1
echo "--- network files"; head -3 /etc/resolver/* /etc/resolv.conf; echo 'show State:/Network/Service/warden/DNS' | scutil
echo "--- agent's log"; cat /var/log/warden-agent.log | tail -40; echo "--- boot log"; tail -25 /var/log/warden-boot.log
echo "case script ends, fail=$fail"; exit $fail
```

`probe.sh`:

```sh
#!/bin/bash
# Only shows what this guest's own tools say, in the throwaway clone. Run under the agent that goes on.
r() { echo "\$ $*"; "$@" 2>&1; echo "exit $?"; }
sw_vers; id; csrutil status; launchctl managername; launchctl manageruid
for v in $(env | grep -E 'cert\.pem|certs' | cut -d= -f1); do unset "$v"; done
R=com.apple.trust-settings.admin
security authorizationdb read $R > /tmp/was.plist 2>/tmp/e; echo "read $R: exit $?: $(cat /tmp/e)"; grep -vE 'xml|DOCTYPE' /tmp/was.plist
r security authorizationdb write $R allow
echo '$ security authorizationdb write '$R' < what was read'; security authorizationdb write $R < /tmp/was.plist 2>&1; echo "exit $?"
echo "--- the rights that guard a change of a right"
for x in config.modify. config.add. is-root; do echo "[$x]"; security authorizationdb read $x 2>&1 | grep -vE 'xml|DOCTYPE'; done
curl -fsS http://artifacts/ca -o /tmp/ca.pem || curl -fsS http://artifacts/ca.crt -o /tmp/ca.pem; head -1 /tmp/ca.pem
r security add-trusted-cert -d -r trustRoot -k /Library/Keychains/System.keychain /tmp/ca.pem
echo "--- is the certificate in the keychain all the same, and trusted?"
security find-certificate -a /Library/Keychains/System.keychain | grep '"labl"'
r security dump-trust-settings -d
r security verify-cert -c /tmp/ca.pem
echo "--- what goes through the system's trust today"
nscurl https://example.com/ > /tmp/n.out 2>&1; echo "nscurl exit $?"; head -c 700 /tmp/n.out; echo
curl -sS -o /dev/null -w 'curl, no variable: http %{http_code}\n' https://example.net/ 2>&1; echo "exit $?"
echo "--- the system's log of the refusal"
log show --last 3m --style compact --predicate 'process == "authd" OR subsystem == "com.apple.Authorization"' 2>&1 | grep -iE 'trust-settings|config\.modify|denied|fail|interaction' | cut -c1-300 | tail -25
echo "probe ends"
```
