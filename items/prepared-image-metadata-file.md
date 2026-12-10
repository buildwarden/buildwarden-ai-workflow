# A prepared image's optional metadata file

## What and why

Saved for scoping on 2026-12-10, from the design sitting of `k2-vz-binary`, in Jeff's
words: a prepared image should be able to have an optional metadata file associated with
it, used as the image's metadata, which explicitly also names the hash of the image, so it
is not easily confused when found separate from its image.

What it came from:

- The `vm-disk-chain/v1` payload requires `prepared_by` ("warden <version>") inside the
  signed payload for a layer of `kind: prepared`. GLOBAL-12 says what is known about a
  component, its version included, is unsigned metadata at most: optional, and never needed
  by a reader. All four VM drivers write it today.
- Jeff, 2026-12-10: `prepared_by` is a metadata record, not the image's recorded
  fingerprint for the environment; it cannot be kept fully consistent build to build.
- As provenance it should not stand in the way of a pre-generated image shared among
  several hosts, uploaded to S3 after preparation or the like. `kind: prepared` is defined
  as "produced by warden", which assumes the host that boots an image also prepared it.

Not traced: how the code records an image a host fetched after another host prepared it.
`k2-vz-binary` leaves the stamp as it is.
