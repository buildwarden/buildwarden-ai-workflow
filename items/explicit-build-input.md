# A build's input is named, never found

## What and why

`warden` builds what a project names and nothing it happens to find, so a project builds the same
thing on every machine. Third part of K5.
Brief: https://claude.ai/artifact/QtDcBH1wEEfffUqu6hT7th. Registry design: buildwarden's
docs/design/driver-registry.md, "The build input".

## Decided by Jeff

- 2026-12-26 (card): "Yes, with both recommendations": both items at priority 4; the relay image's
  variable becomes WARDEN_RELAY_IMAGE; `warden build` takes a directory only.

## For the designer

- Without a rename, an existing WARDEN_IMAGE would silently make a relay image the build's image:
  say in the guide's breaks how someone who set it finds out.
- The container driver already takes a script and a base image from `warden` (`start.base_image`),
  since `warden` translates the Containerfile.
- examples/ holds two Windows directories that rely on finding build.ps1.
- driver/linuxguest's FROM lookup is also what `image prepare` uses to fetch cloud images.
