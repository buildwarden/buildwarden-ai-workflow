# loop-requires-host: validate/macos-any at buildwarden-ai-workflow 8092a88acfa4

Session `macbook.attended-20261224T011157Z` (attended; Jeff away, nothing needed him), 2026-12-24. Mac,
Apple M5 Max, macOS 27.2.1, `go1.26.5 darwin/arm64`, Homebrew's `claude` at
`/opt/homebrew/bin/claude`. Worktrees detached and clean at the pushed heads,
unchanged through the run: buildwarden-ai-workflow
`8092a88acfa4ed840987e2279e721099a9969f03`, buildwarden
`fba93472426db6bb978a2a20b20736ac6d9267a4`, buildwarden-driver-container
`f42eed5815cd1aa95e2ccb738556956db89f4629`. Unprivileged, no install, no
container runtime; under `caffeinate -i -s`. Each command ran once.

## Result: **fail**

```
(ai-workflow) make build: exit 0 in 1s
(ai-workflow) make test: exit 2 in 64s
(buildwarden) make build: exit 0 in 4s
(buildwarden) ./dist/warden --help: exit 0 in 0s
(buildwarden) make test: exit 0 in 59s
(buildwarden) make conformance TARGETS=collector-disk: exit 0 in 7s
(driver-container) make build: exit 0 in 0s
(driver-container) make test: exit 0 in 57s
```

buildwarden's conformance: every suite passed against collector-disk:

```
bootstrap-config v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 1 not applicable
collector-inputs v0.1.0, conformance v0.1.0: 16 passed, 0 failed, 3 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 14 passed, 0 failed, 1 not applicable
executor-initialize v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
relay-claim v0.1.0, conformance v0.1.0: 2 passed, 0 failed, 0 not applicable
relay-guest-api v0.1.0, conformance v0.1.0: 0 passed, 0 failed, 0 not applicable
conformance: every suite passed against every target that ran: collector-disk
```

The one failure is ai-workflow's `TestTick` (package `native`), in five of its
subtests:

```
    --- FAIL: TestTick/worked (3.86s)
    --- FAIL: TestTick/forced (1.88s)
    --- FAIL: TestTick/claude_failed (2.04s)
    --- FAIL: TestTick/left_a_lease (2.01s)
    --- FAIL: TestTick/left_a_change_in_the_queue_state (1.98s)
    --- FAIL: TestTick/a_stale_host (1.97s)

    --- FAIL: TestTick/worked (3.86s)
        tick_test.go:465: exit 1, want 0
            
            native-tick m session 20261224T011225Z in /var/folders/4m/c4_8507d2_34mhx8_l_29f8w0000gn/T/TestTickworked1060997249/001/loop
            mkdir -p dist && cp fake-wf.sh dist/wf && echo built >>"${BUILD_LOG:-/dev/null}"
            
            prepared	qemu-any	ok
            auth: ANTHROPIC_API_KEY from the environment
            Invalid API key · Fix external API key
            claude exited 1
            claude exited 1
            status: pushed failed (claude exited 1)
```

**The trunk fails the same way.** `go test -count=1 -run 'TestTick$' ./native/`
at origin/main `f61e0a2c7fac` fails with the same `Invalid API key` lines. The
item did not cause it; the Mac shows it.

**The cause, read from the code:** `native/native-tick.sh` line 111 puts
Homebrew's directories ahead of the caller's PATH:

```
export PATH="$HOME/.local/bin:/opt/homebrew/opt/rustup/bin:$HOME/.cargo/bin:$HOME/.local/share/mise/shims:/opt/homebrew/bin:/usr/local/bin:$PATH"
```

`TestTick` puts its fake `claude` first on the PATH it gives the script, but
the script then finds Homebrew's real `claude` first on this Mac. That claude
ran with the test's fake key and exited 1 ("Invalid API key"), so the runs
that want claude's exit 0 or 5 got 1. On a host with no `claude` in those
directories, such as CI's Linux, the fake is found and the test passes.
`TestTick` itself says the PATH must be set after the script prepends its
directories (`api_key` and `api_key_check` cases do so); the whole-script run
cannot. A fix in the script or the test, not in this machine, is needed: for
example, the script prepends only directories that hold no command already
found, or the test runs it with a `HOME` and directories where Homebrew's
claude is not reachable.
