## What and why

The program document says that the relay is Linux only and that vz moves to the minimal Linux VM at M6. It replaces the idea program-doc-vz-relay-vm.

What it saves: relay pull requests and releases stop waiting for GitHub's scarce Mac runners, and vz is moved and validated once, not twice.

## Decided by Jeff

- 2026-12-23, in his words: the relay is to be "linux only + minimal linux VMs for both architectures and remove mac support", ahead of the drivers' move to it.
- 2026-12-23, on a card: the brief is approved, with the Mac CI job removed first (relay-ci-no-mac) and the rest after relay PR 17.

## Decided without Jeff

- The Risks bullet "Host mode on Windows" is removed: with a Linux-only relay it is no longer a risk of the program. Its wording is kept under Amendments.
- M3's follow-on items gain `minimal-vm-vz`, and Order names what `vz-relay-vm` waits for, as those items' own `after` gives it.
