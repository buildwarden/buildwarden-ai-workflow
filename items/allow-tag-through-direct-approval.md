# allow-tag-through-direct-approval

## From Jeff

- 2026-12-18, on a tag an item's pin needed (`v0.7.0-dev.7`, for
  k3-hyperv-binary): "Please push it for now as an exception. We don't need
  to make the process change right away, but I'd like to allow for it to be
  allowed under explicit approval by me during the release process (I.e.
  approval at design isn't enough, it should be done as an attended
  action)".
- 2026-12-18: the name, "allow-tag-through-direct-approval".

## Context, for whoever scopes it (not his decisions)

- `LOOP.md` has creating, moving or deleting a tag under "Never", and "A
  development tag is made only when a consumer's pin needs one, by Jeff".
- The exception could not be carried out: the cloud session's push of the
  tag was refused (HTTP 403), so Jeff pushed it. A session would need to be
  able to push a tag for this change to do anything.
- Until then Jeff runs a script of his own, `push-tag OWNER/REPO COMMIT
  TAG` (a temporary shallow clone, an annotated tag, a yes/no, the push),
  and a session that needs a tag gives him that one line.
