# old-drivers-removal: validate/macos-finch at buildwarden 988f301a77c6

Session `macbook.attended-20261229T023737Z`, 2026-12-29 02:37 to 02:47Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple
M5 Max, macOS 27.2.1, darwin/arm64. Worktrees detached and clean at the pushed heads, which had not moved at the end:

- buildwarden `988f301a77c6bf8e68d8e471872b7afc4c528703` (PR 224)
- buildwarden-specs `1839dcf10eaf774ae9a2bcad4debdc6ef2c01f5c` (PR 35), prose alone, and buildwarden-relay
  `c0cf9759e403e551842764f20138fe099e90a549` (PR 35), `AGENTS.md` and `docs/` alone: nothing was run in these two

No sudo, no setting changed.

## Result: **pass**

finch v1.19.0 (nerdctl v2.2.2).

1. `make integration-test INTEGRATION_DRIVER=finch@1.0.0-dev.1`: exit 0, 62 passed, 0 failed, with the released driver it installs.
2. **Java.** The separate finch driver was built from its trunk (`e754ab4823a9`) with a `go.work`, outside both checkouts, that takes
   the kit from this head; the agent inside it holds this head's new request for `/ca.jks`. `warden` stood alone, as in `macos-vz`.

| Build | Seen |
|---|---|
| `examples/Dockerfile.maven` | exit 0, 1103 signatures valid, 274 HTTPS records of repo.maven.apache.org |
| `examples/Dockerfile.gradle` | exit 0, 19 signatures valid, the three HTTPS downloads of junit's and hamcrest's descriptions |
| each again with one `RUN` of the round's own after it | exit 0; `/etc/warden/certs.jks` is byte for byte what `http://artifacts/ca.jks` gives, and Java's keytool reads one trusted certificate in it |

**A first try of the Java builds failed**, all four, exit 1 before any container, by the round's own mistake: the driver was copied out of
its source tree, and a driver of no version makes its helper images from that tree. Its message said so. Run from its `dist`, all four passed.

No container and no network of warden's was left.

The Java builds:

```
Tue Dec 29 02:45:30 UTC 2026
1fe61b123b1c8aff3955f5360c4a0e000f163502c269624781e0f59373636b95  A/warden
48a1434fc5e3379a0905e3397728cc366f76accd9adfec3508170af3bab8f608  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/odr-kit/dist/warden-driver-finch
== maven: exit 0 in 18s
[INFO] BUILD SUCCESS
[INFO] Resolving junit:junit:jar:4.13.2
warden: build SUCCEEDED (output: out/maven)
  SIGNATURES: ✅ All 1103 signatures valid
  COMPLETENESS: ✅ All channels closed
HTTPS records: 274
✅ GET https://repo.maven.apache.org/maven2/org/junit/junit-bom/5.12.1/junit-bom-5.12.1.pom (1104 bytes)
✅ GET https://repo.maven.apache.org/maven2/org/junit/junit-bom/5.14.4/junit-bom-5.14.4.pom (1107 bytes)
✅ GET https://repo.maven.apache.org/maven2/org/junit/junit-bom/5.14.2/junit-bom-5.14.2.pom (1107 bytes)
✅ GET https://repo.maven.apache.org/maven2/org/junit/junit-bom/5.10.3/junit-bom-5.10.3.pom (1105 bytes)
✅ GET https://repo.maven.apache.org/maven2/org/junit/junit-bom/5.11.2/junit-bom-5.11.2.pom (1104 bytes)
✅ GET https://repo.maven.apache.org/maven2/org/junit/junit-bom/5.14.1/junit-bom-5.14.1.pom (1107 bytes)
  "version": "dev",
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/odr-kit/dist/warden-driver-finch",
  "sha256": "48a1434fc5e3379a0905e3397728cc366f76accd9adfec3508170af3bab8f608",
  "found": "PATH",
== gradle: exit 0 in 21s
BUILD SUCCESSFUL in 1s
\--- junit:junit:4.13.2
\--- junit:junit:4.13.2 (n)
warden: build SUCCEEDED (output: out/gradle)
  SIGNATURES: ✅ All 19 signatures valid
  COMPLETENESS: ✅ All channels closed
HTTPS records: 3
✅ GET https://repo.maven.apache.org/maven2/junit/junit/4.13.2/junit-4.13.2.pom (4676 bytes)
✅ GET https://repo.maven.apache.org/maven2/org/hamcrest/hamcrest-core/1.3/hamcrest-core-1.3.pom (419 bytes)
✅ GET https://repo.maven.apache.org/maven2/org/hamcrest/hamcrest-parent/1.3/hamcrest-parent-1.3.pom (652 bytes)
  "version": "dev",
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/odr-kit/dist/warden-driver-finch",
  "sha256": "48a1434fc5e3379a0905e3397728cc366f76accd9adfec3508170af3bab8f608",
  "found": "PATH",
== mavencmp: exit 0 in 11s
-rw-r--r--+ 1 root root 900 Dec 29 02:46 /etc/warden/certs.jks
66aef0e301526ff04b8b6628371c2d09a6fef0f88f6bc88c8d57b6572ceeccf3  /etc/warden/certs.jks
66aef0e301526ff04b8b6628371c2d09a6fef0f88f6bc88c8d57b6572ceeccf3  /tmp/ca.jks
GRADLE_OPTS=-Djavax.net.ssl.trustStore=/etc/warden/certs.jks -Djavax.net.ssl.trustStorePassword=changeit
MAVEN_OPTS=-Djavax.net.ssl.trustStore=/etc/warden/certs.jks -Djavax.net.ssl.trustStorePassword=changeit
Your keystore contains 1 entry
[INFO] BUILD SUCCESS
[INFO] Resolving junit:junit:jar:4.13.2
certs.jks is /ca.jks, byte for byte
warden, Dec 29, 2026, trustedCertEntry,
warden: build SUCCEEDED (output: out/mavencmp)
  SIGNATURES: ✅ All 1103 signatures valid
  COMPLETENESS: ✅ All channels closed
HTTPS records: 274
✅ GET https://repo.maven.apache.org/maven2/org/junit/junit-bom/5.12.1/junit-bom-5.12.1.pom (1104 bytes)
✅ GET https://repo.maven.apache.org/maven2/org/junit/junit-bom/5.14.4/junit-bom-5.14.4.pom (1107 bytes)
✅ GET https://repo.maven.apache.org/maven2/org/junit/junit-bom/5.11.2/junit-bom-5.11.2.pom (1104 bytes)
✅ GET https://repo.maven.apache.org/maven2/org/junit/junit-bom/5.14.1/junit-bom-5.14.1.pom (1107 bytes)
✅ GET https://repo.maven.apache.org/maven2/org/junit/junit-bom/5.14.2/junit-bom-5.14.2.pom (1107 bytes)
✅ GET https://repo.maven.apache.org/maven2/org/junit/junit-bom/5.10.3/junit-bom-5.10.3.pom (1105 bytes)
  "version": "dev",
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/odr-kit/dist/warden-driver-finch",
  "sha256": "48a1434fc5e3379a0905e3397728cc366f76accd9adfec3508170af3bab8f608",
  "found": "PATH",
== gradlecmp: exit 0 in 11s
-rw-r--r--. 1 root root 901 Dec 29 02:46 /etc/warden/certs.jks
5fd13ad673b9a57173a6cf9ee757667e36ba9f320f0ab87800c8dd0133abcc04  /etc/warden/certs.jks
5fd13ad673b9a57173a6cf9ee757667e36ba9f320f0ab87800c8dd0133abcc04  /tmp/ca.jks
BUILD SUCCESSFUL in 1s
GRADLE_OPTS=-Djavax.net.ssl.trustStore=/etc/warden/certs.jks -Djavax.net.ssl.trustStorePassword=changeit
MAVEN_OPTS=-Djavax.net.ssl.trustStore=/etc/warden/certs.jks -Djavax.net.ssl.trustStorePassword=changeit
Your keystore contains 1 entry
\--- junit:junit:4.13.2
\--- junit:junit:4.13.2 (n)
certs.jks is /ca.jks, byte for byte
warden, Dec 29, 2026, trustedCertEntry,
warden: build SUCCEEDED (output: out/gradlecmp)
  SIGNATURES: ✅ All 19 signatures valid
  COMPLETENESS: ✅ All channels closed
HTTPS records: 3
✅ GET https://repo.maven.apache.org/maven2/junit/junit/4.13.2/junit-4.13.2.pom (4676 bytes)
✅ GET https://repo.maven.apache.org/maven2/org/hamcrest/hamcrest-core/1.3/hamcrest-core-1.3.pom (419 bytes)
✅ GET https://repo.maven.apache.org/maven2/org/hamcrest/hamcrest-parent/1.3/hamcrest-parent-1.3.pom (652 bytes)
  "version": "dev",
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/odr-kit/dist/warden-driver-finch",
  "sha256": "48a1434fc5e3379a0905e3397728cc366f76accd9adfec3508170af3bab8f608",
  "found": "PATH",
containers left: 0; warden networks left: 0
Tue Dec 29 02:46:31 UTC 2026
```

The first try:

```
Tue Dec 29 02:45:14 UTC 2026
1fe61b123b1c8aff3955f5360c4a0e000f163502c269624781e0f59373636b95  A/warden
48a1434fc5e3379a0905e3397728cc366f76accd9adfec3508170af3bab8f608  jd/warden-driver-finch
== maven: exit 1 in 1s
  To fix: run 'make build' in the container driver's source tree (buildwarden/buildwarden-driver-container) and use a driver of its dist
[warden] ERROR: holder image: building ./cmd/warden-pause from source: <round>/jd/warden-driver-finch (version dev) is not inside a buildwarden-driver-container source tree
warden: build FAILED
HTTPS records: 0
```

The script, and the go.work:

```sh
#!/bin/bash
# old-drivers-removal, macos-finch case 2: Java, with the separate finch driver built from its trunk on this head's kit.
cd "$(dirname "$0")" || exit 1
L=$PWD; unset WARDEN_REGISTRIES WARDEN_CONFIG WARDEN_DRIVER; export WARDEN_DRIVER_DIR=$L/Dempty WARDEN_DRIVER_INSTALL=never
export GOWORK=$L/work/go.work PATH=~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/odr-kit/dist:~/.local/share/mise/installs/go/1.26.5/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin
date -u; shasum -a 256 A/warden ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/odr-kit/dist/warden-driver-finch
for x in maven gradle mavencmp gradlecmp; do
  t=$(date +%s); A/warden --color never build --driver finch --guest container:linux --dockerfile cases/$x/Dockerfile -o out/$x cases/$x > $x.log 2>&1; echo "== $x: exit $? in $(($(date +%s)-t))s"
  grep -E 'SUCCEEDED|ERROR|FAILED|To fix|byte for byte|certs.jks|/tmp/ca.jks|contains|trustedCert|BUILD|_OPTS|junit:junit' $x.log | cut -c1-260 | sort -u
  A/warden --color never inspect out/$x > $x-i.log 2>&1; grep -E 'SIGNATURES|COMPLETENESS' $x-i.log; echo "HTTPS records: $(grep -c 'https://' $x-i.log)"; grep -E 'https://.*(junit|hamcrest)' $x-i.log | cut -c1-200 | head -6; grep -E '"(path|found|version|sha256)"' out/$x/driver.json
done
echo "containers left: $(finch ps -aq | grep -c .); warden networks left: $(finch network ls --format '{{.Name}}' | grep -c warden)"; date -u
go 1.26.3

use (
	~/buildwarden-loop/.scratch/buildwarden/buildwarden/old-drivers-removal
	~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-container/odr-kit
)
```

The step added to each example:

```
RUN set -e; ls -l /etc/warden/certs.jks; curl -fsS -o /tmp/ca.jks http://artifacts/ca.jks; sha256sum /etc/warden/certs.jks /tmp/ca.jks; cmp /etc/warden/certs.jks /tmp/ca.jks && echo "certs.jks is /ca.jks, byte for byte"; keytool -list -keystore /etc/warden/certs.jks -storepass changeit 2>/dev/null | grep -i -E 'type|contains|Entry'; env | grep -E '^(MAVEN|GRADLE)_OPTS'
```

The integration test (its checks):

```
Tue Dec 29 02:41:42 UTC 2026
[warden] registry: https://buildwarden.github.io/buildwarden-registry
[warden] downloading finch 1.0.0-dev.1 for darwin/arm64 from https://github.com/buildwarden/buildwarden-driver-container/releases/download/v1.0.0-dev.1/warden-driver-container-darwin-arm64
[warden] installed finch 1.0.0-dev.1: $TMPDIR/tmp.7AnJavAfKD/warden-driver-finch
━━━ Test 0: [runtime] cli, WARDEN_CTR_CLI and --runtime are refused ━━━
  ✓ warden build refuses cli = "./rt" and does not run it
  ✓ warden clean refuses cli = "./rt" and does not run it
  ✓ warden doctor refuses cli = "./rt" and does not run it
  ✓ warden clean --driver qemu does not read it and does not run it
  ✓ warden clean beside driver = "qemu" does not read it and does not run it
  ✓ warden doctor refuses the program's path in --runtime
  ✓ warden doctor refuses the program's path in WARDEN_CTR_CLI
  ✓ warden clean --driver hyperv ignores the file's value
━━━ Test 0b: the config file is --config, else WARDEN_CONFIG, else ./warden.toml ━━━
  ✓ warden doctor --config: the first line names that file
  ✓ warden doctor with WARDEN_CONFIG: the first line names that file
  ✓ warden doctor: the first line names ./warden.toml
  ✓ warden build --config /nonexistent exits 1
  ✓ warden clean --config /nonexistent exits 1
  ✓ warden doctor --config /nonexistent exits 1
  ✓ warden build --config "" exits 1 and makes no from-repo
  ✓ warden build exits 1 naming it
  ✓ warden clean exits 1 naming it
  ✓ warden doctor exits 1 naming it
  ✓ warden doctor passes with WARDEN_CONFIG naming it
  ✓ warden build exits 1 before any container exists
  ✓ a path with no certificate: warden build exits 1
  ✓ a path with no certificate: warden doctor exits 1 naming it
  ✓ a path with no certificate: warden clean exits 0
  ✓ a CA directory: warden doctor prints "warning..."
  ✓ a CA directory: warden doctor prints "upstream CA $TMPDIR/tmp.6Le1IZ5zb5/roots/c.cer..."
  ✓ a CA directory: warden doctor prints "upstream CA $TMPDIR/tmp.6Le1IZ5zb5/roots \(\[relay\] upstream_ca_certs\)..."
  ✓ the build succeeds, and the go first on PATH was not run
━━━ Test 1: Self-build (COPY provenance + Go modules + artifact) ━━━
  ✓ the output is where the named file says, and no from-repo was made
  ✓ All signatures valid
  ✓ All channels closed
  ✓ Environment entry
  ✓ go.mod via relay
  ✓ go.sum via relay
  ✓ main.go via relay
  ✓ relaycfg.go via relay
  ✓ ledger.go via relay
  ✓ driver.go via relay
  ✓ No .git leaked
  ✓ No .warden leaked
  ✓ Warden binary posted
━━━ Test 2: Simple demo (pip build + deterministic wheel artifact) ━━━
  ✓ the config: line names the file
  ✓ on stderr: warning...
  ✓ on stderr: upstream CA $TMPDIR/tmp.6Le1IZ5zb5/roots/c.cer...
  ✓ on stderr: upstream CA $TMPDIR/tmp.6Le1IZ5zb5/roots \(\[relay\] upstream_ca_certs\)...
  ✓ the output is where the named file says, and no from-repo was made
  ✓ All signatures valid
  ✓ All channels closed
  ✓ Python base image
  ✓ PyPI package index
  ✓ Python hosted files
  ✓ requests sdist fetched
  ✓ Wheel artifact posted
  ✓ Wheel size is 65027 bytes
  ✓ JSON valid and ledger passes
  ✓ inputs/Containerfile is the submitted file
  ✓ inputs/build.sh recorded
  ✓ no inputs/Dockerfile
━━━ Test 3: npm install (Node ecosystem), the driver named by a project's warden.toml ━━━
  ✓ All signatures valid
  ✓ All channels closed
  ✓ built with driver = "finch" in the project's warden.toml
  ✓ npm registry
  ✓ lodash package
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  Results: 62 passed, 0 failed
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  ALL INTEGRATION TESTS PASSED
make integration-test: exit 0
Tue Dec 29 02:45:14 UTC 2026
containers left: 0; warden networks left: 0
### net after 02:46:38Z
lo0 inet: 13
real	0m0.035s
HTTP/2 200 
utun: 8 bridge: 1
```
