# VooziraRemote

VooziraRemote is a free and open-source remote computer access tool for Windows.
The same program runs on both computers. When it opens, it shows your own
9-digit address automatically. Enter the other computer's address to request a
connection. The person at the other computer must press **Accept** before any
screen is shared or any control is allowed. There is no hidden or unattended
access mode. Either side can disconnect at any time, and a dropped connection
retries automatically until a person disconnects it manually.

## Download

Download `VooziraRemote-Setup.exe` from the GitHub Releases page of this
repository and run it. It installs for the current user, creates Desktop and
Start Menu shortcuts, and can be removed from Windows Settings > Apps.

The portable `VooziraRemote.exe` is also published with each release.

## How to use

1. Install and open VooziraRemote on both computers.
2. Note the 9-digit **Your Address** shown on the computer to be viewed.
3. On your computer, enter that address in **Remote Computer** and connect.
4. On the other computer, press **Accept**.
5. The remote screen opens full-screen. Use **Disconnect** to end the session.

## Privacy

- A session starts only after the host presses Accept.
- Screen frames and mouse/keyboard input pass through the relay server only
  for the active session.
- No account is required and no screen content is recorded by the program.
- Do not share your address with anyone you do not trust, and never accept a
  connection you did not expect.

See [PRIVACY.md](PRIVACY.md) for details.

## Build from source

Requirements: Go 1.23 or newer.

```powershell
# 1. Build the app
cd agent
go build -o ..\VooziraRemote.exe .

# 2. Build the installer (embeds the app built above)
Copy-Item ..\VooziraRemote.exe ..\installer\payload.exe
cd ..\installer
go build -o ..\VooziraRemote-Setup.exe .
```

Official releases are built automatically by GitHub Actions from this
repository (see `.github/workflows/build.yml`). The relay server source is in
`relay/relay.php` and the browser viewer source is in `viewer/index.html`.

## Code signing policy

Free code signing provided by SignPath.io, certificate by SignPath Foundation.

Only release binaries built by the GitHub Actions workflow in this repository
from a tagged release are submitted for signing. Locally built binaries are
never signed. Every signing request is manually approved by the project
maintainer before release. See [CODE_SIGNING_POLICY.md](CODE_SIGNING_POLICY.md).

## License

MIT. See [LICENSE](LICENSE).
