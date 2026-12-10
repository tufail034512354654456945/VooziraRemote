# Code Signing Policy

Free code signing provided by SignPath.io, certificate by SignPath Foundation.

## What is signed

- `VooziraRemote.exe` (portable app)
- `VooziraRemote-Setup.exe` (installer)

Only binaries produced by the GitHub Actions workflow in this repository
(`.github/workflows/build.yml`) from a tagged release (`v*`) are submitted
for signing. Binaries built on a local machine are never signed.

## Roles

Multi-factor authentication (MFA) must be enabled on both GitHub and
SignPath for every person listed.

- Maintainer / Author: tufail034512354654456945
- Reviewer: tufail034512354654456945
- Approver (approves each signing request): tufail034512354654456945

One person may hold more than one role, but each role must be named.

## Process

1. A release is tagged (`vX.Y.Z`) in this repository.
2. GitHub Actions builds the binaries from the tagged source.
3. The signing request is submitted to SignPath.
4. The approver manually reviews and approves the request.
5. The signed binaries are published on the GitHub Releases page.

## Privacy

The program connects to the relay server only to establish a session that the
host has accepted. See [PRIVACY.md](PRIVACY.md).
