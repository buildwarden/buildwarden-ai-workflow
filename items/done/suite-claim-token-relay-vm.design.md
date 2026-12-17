# suite-claim-token-relay-vm: design

`driver-contract` v1 gives the claim token a form, 64 lowercase hex digits made
from 32 random bytes, which the orchestrator MUST send; the driver suite's
lifecycle tier sends such a token. One work entry, buildwarden/buildwarden on
`program/componentization`, one PR. Read at `origin/program/componentization`
(d0285551).

## Decisions

1. **The brief's approach, unchanged.** "In buildwarden on
   program/componentization, driver-contract v1 states that claim_token is 64
   lowercase hex digits (32 random bytes), the form warden's driver.RandomToken
   already makes, and that an orchestrator MUST send that form; the driver
   suite's lifecycle tier sends such a token."
2. **The form is a new orchestrator requirement, DRV-85, placed after DRV-41.**
   Its text:

   > **DRV-85.** The orchestrator MUST make the claim token of each build from
   > 32 bytes of a cryptographically secure random source, and MUST send it as
   > `start`'s `claim_token` written as 64 lowercase hexadecimal digits
   > (`0-9`, `a-f`).

   Why: a requirement with an identifier is how v1 binds a role, and 85 is the
   next free number (DRV-84 is the highest). "Cryptographically secure" says
   what "random" means for the only secret a driver is given; warden's
   `driver.RandomToken` (`crypto/rand`) already meets it.
3. **The document states the form where a reader meets the token.** Under
   "Scope and roles", Terms, after the build ID: "A *claim token* is 64
   lowercase hexadecimal digits, made by the orchestrator for one build from 32
   random bytes (DRV-85)." The `claim_token` row of `start`'s fields keeps its
   text and adds: "Its form (DRV-85) can be put on a kernel command line or any
   other boot channel as it is, without quoting or encoding." The `start`
   example's `claim_token` becomes 64 lowercase hex digits. Why: use cases 2
   and 3, an orchestrator's author and a driver's author each find it where
   they look.
4. **The schema states it too.** `v1.schema.json` gains `$defs/claim-token`,
   `{"description": "64 lowercase hexadecimal digits (DRV-85).", "type":
   "string", "pattern": "^[0-9a-f]{64}$"}`, beside `build-id`, and `start`'s
   `claim_token` becomes `{"$ref": "#/$defs/claim-token"}` (today
   `minLength: 1`). Its two copies, `cmd/warden/driver-contract-v1.schema.json`
   and `conformance/driver/v1.schema.json`, are copied again. Why: the schema
   is part of the contract, and `build_id`'s form is stated the same way.
5. **No requirement on the driver.** A driver is not required to check the
   token's form, and the kit (`driver/drivercmd`) does not check it, as neither
   checks `start`'s `build_id` against its pattern today. Why: the brief puts
   the MUST on the orchestrator; a driver-side refusal would be a new driver
   obligation, a kit change and a suite case, which the brief does not ask for.
6. **DRV-85 is not machine-checked.** "Requirements that are not
   machine-checked" turns the row `| DRV-41 | A requirement on the
   orchestrator's messages |` into `| DRV-41, DRV-85 | Requirements on the
   orchestrator's messages |`. Why: the suite plays the orchestrator and cannot
   check another orchestrator's tokens, as for DRV-41; `TestRequirementsCovered`
   requires the entry.
7. **The suite's token.** The lifecycle tier makes each build's token from 32
   bytes of `crypto/rand`, hex-encoded, in place of `newID() + newID()`; how is
   the builder's. `newID` keeps making build IDs. Why: the suite is an
   orchestrator (Scope and roles) and DRV-85 binds it.

## How it works

`conformance/driver/lifecycle.go`, `startFor`: `token: newToken()` where
`newToken` returns `hex.EncodeToString` of 32 bytes read from `crypto/rand`
(a read error fails the start, as the other setup errors there do). The token
goes, as today, into `start`'s `claim_token` and into the suite's collector
(`collector.Config.Token`). Nothing else in the suite, in warden, in the kit
or in `tools/relay-vm` changes. The relay VM's init accepts the token, so a
driver that boots it passes the lifecycle tier's claim.

The drivers' kit pins (extract-firecracker, extract-qemu) move to this
change in their own builds, after it merges.

## What a user sees

None. warden already sends this form and its behaviour does not change; the
copy of the schema under `cmd/warden/` changes in its `start` definition,
which warden does not validate its own messages against.

## Defaults and fallbacks

None.

## Security

The claim token is the only secret a driver is given and gates the claim of
the relay (relay-claim, CLAIM-5). The contract now fixes its strength at 256
bits from a cryptographically secure source, which warden already meets, so
warden's posture is unchanged; the suite's token rises from about 41 bits
(16 characters of `[a-z0-9]`) to 256. The token is still never printed and
not in the build record (DRV-59). The relay's comparison and the relay VM's
check are unchanged. A fixed hex form removes the need for a driver to quote
or encode the token on a boot channel, so no driver has to escape a secret.

## Tests

- `specs/specs_test.go`: `TestDriverContractExamples` passes with the new
  `start` example. `TestDriverContractSchemaRefuses` gains `start` cases, each
  otherwise valid, refused for its `claim_token` alone: the old 16-character
  form, 64 upper-case hex digits, 63 hex digits, and 65 hex digits.
- `conformance/driver`: a test that the suite's `start` for a build (not a
  probe) is valid against the embedded schema's `start`, so its token is of
  the form, and that two builds get different tokens.
  `TestRequirementsCovered` passes with DRV-85 listed. The existing copy
  tests (`static_test.go`, `cmd/warden/drivercall_test.go`) pass with the
  schema copied again.
- `driver`: a test that `RandomToken` returns a string matching
  `^[0-9a-f]{64}$`, so the reference orchestrator meets DRV-85.
- Native: the item names no host. Use case 1, the lifecycle tier passing
  against firecracker on linux-kvm and qemu on macos-qemu with the relay VM,
  is shown by extract-firecracker's and extract-qemu's native validation once
  their kit pins move to this change; neither driver is a binary in this
  repository to run the suite against here.
