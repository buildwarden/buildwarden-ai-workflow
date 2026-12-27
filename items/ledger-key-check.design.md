# ledger-key-check: design

Approved by Jeff, 2026-12-27; written against buildwarden's `program/componentization`. The item is held
until the program lands: on resume, check it against the code as it is then.

## Decisions

1. **warden compares the key the relay reported at the claim (`ledger_public_key`) with the key
   in the header of the ledger it received, and a difference fails the build.** It is the
   brief's approach.
2. **The check runs once, when the ledger is complete and before it is compressed**, in the
   shared session code, so that every driver has it and none implements it.
3. **It compares keys and does not verify the ledger.** An altered ledger that was not signed
   again fails `warden inspect` already; one that was signed again needs this check.
4. **A ledger with no readable header is not a mismatch.** A build that ends without one is
   reported as it is today.
5. **The documentation says what the signature shows**: that these records happened in this
   order. A provider attests to a ledger by signing the whole of it, after any cut.

## How it works

`Session.ClaimRelay` keeps the reply's key. When the build's outputs are final, the session
reads the ledger's header and compares. `cmd/collector` uses the same session code, so it checks
too, and still prints the key.

The ledger specification says in "Purpose" what the signature shows and that a provider signs
the whole ledger. The guide's ledger page says the same with a short example.

## What a user sees

On a mismatch, whatever the build's own exit code, warden exits with its own failure code and
prints:

    The ledger was not signed by this build's relay: it carries the key <hex>, and the
    relay reported <hex> when it was claimed. Do not use this ledger. It was changed after the
    relay wrote it, or it belongs to another build.

The ledger stays in the output directory, as evidence.

## Defaults and fallbacks

None. The check has no switch.

## Security

It closes one gap: a party between the relay and warden's output directory that rewrites the
ledger and signs it again with its own key. It does not help against one that also controls the
claim's reply, or that changes the ledger after warden has finished.

## Tests

- A ledger signed with another key fails the build, with both keys in the message.
- A ledger with the claimed key passes, compressed or not.
- A build that ends with no ledger, or an empty one, reports what it reports today.
