# round-container

## What and why

The `finch`, `podman` and `docker` drivers were built on a commit of `warden`'s kit,
from which no release may be made once they release from `main`, and ran relay
`1.0.0-dev.1`. They are now built on `warden` `v0.7.0-dev.11` and run relay
`1.0.0-dev.2` by default, so that `v1.0.0-dev.2` can be tagged at this item's merge
commit. The driver's own code changes in one line, the relay's address.

With the kit comes the `warden-io` of that release, which runs inside every build.
Since the last pin:

- a step that fails before the build's script, such as installing the relay's
  certificate, is reported through the relay, so the build says what went wrong;
- the Java truststore is the one the relay serves. Every relay that this driver
  supports serves it.
- with the trust mode `exclusive`, the relay's certificate takes the place of the system's
  roots in more of the files that distributions keep them in, Red Hat's among them.

## Decided by Jeff

- q1 (2027-01-01 06:26 PT): "Released". warden `v0.7.0-dev.11` is at buildwarden
  `0eb38684c79a2889260d8792d2af1798e3d34b3b`; he approved its tag on a card
  (2027-01-01 04:45 PT, "Approve both"). `go.mod` pins that release. The default relay
  is `v1.0.0-dev.2`, at buildwarden-relay `9119a6597ead132b93f4c8dab864f0e12cfa15bc`.
- 2027-01-01 10:38 PT (card, "Approve the five separate drivers' move to the new versions, and their tags?"):
  "Approve all, with the tags".

## Decided without Jeff

- **The guide says what this kit refuses**, as round-warden's note f2 asked: a whole
  relay release older than `1.0.0-dev.1` in `relay_source` is refused in every build, and
  only its one binary gets as far as the claim. Tried here with `v0.1.0-dev.3`. The
  guide's example of a mirror named a `v0.4.0`, which reads as such a release, and now
  names `v1.0.0-dev.2`. The kit's own test holds the refusal; none is added here.
- **The guide names driver `v1.0.0-dev.2` before it is tagged**, as the design has it: it
  is right at the tag. Between the merge and the release, its download commands on the
  program branch find nothing.
- **"Later than v0.7.0-dev.10" is now "v0.7.0-dev.11 or later"** in the guide, the README
  and the release notes, as that version exists. `v0.7.0-dev.10` stays the oldest `warden`
  they name: nothing in the kit's change needs a newer one, by reading. No build with it
  is run.
- **The kit pin is called a release, not a commit**, in `AGENTS.md` and the guide.
- **Left as they are:** the text that names the program branch, `program-land`'s.

## Before the tag

The pull request has the label `release`: its dry run does everything the tag's run
does but the tag's check and the publishing. Of those two: `driver-release check-tag`
at the new pin takes a pre-release on the program branch, where the merge commit is;
and the two packages already took this repository's push, for `v1.0.0-dev.1`. Alpine can
still move a package before the tag, which stops the release with nothing published
(`docs/releasing.md`, "Before tagging").
