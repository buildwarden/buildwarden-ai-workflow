# suite-claim-token-relay-vm

## What and why

The driver suite's lifecycle tier sends a 16-character claim token
(`conformance/driver/lifecycle.go`, `newID()+newID()`), but the relay VM's
init (`tools/relay-vm/init`) accepts only 64 lowercase hex digits, and
`driver-contract` gives `claim_token` no format. So every driver that boots
the relay VM fails the lifecycle tier: firecracker on linux-kvm and qemu on
macos-qemu. warden passes because `driver.RandomToken` makes 64 hex digits.
The fix states the form in `driver-contract` v1, which an orchestrator MUST
send, and makes the suite send it. It blocks extract-firecracker and
extract-qemu, whose kit pins move to it once it merges.

## Decided by Jeff

- The token's form is specified in the contract (64 lowercase hex digits),
  not only fixed in the suite, so another orchestrator cannot break a driver
  (2026-12-17).
- The relay VM's init keeps its check; relay-claim is unchanged.
- One item for both drivers: suite-claim-token-relay-vm-qemu was merged into
  this one, and extract-qemu waits on it with `after`.
- Priority 3.

## Decided without Jeff

- The form is a new orchestrator requirement, DRV-85, with the token made
  from a cryptographically secure source: how v1 binds a role, and what
  "random" means for the only secret a driver is given; warden meets it.
- The schema states the form too (`$defs/claim-token`, `^[0-9a-f]{64}$`),
  as it does `build_id`'s, and its two copies are copied again.
- No requirement on the driver and no check in the kit: the brief puts the
  MUST on the orchestrator, and `start`'s `build_id` is not checked by
  drivers either.
- DRV-85 joins DRV-41 as not machine-checked: the suite plays the
  orchestrator and cannot check another's tokens.
