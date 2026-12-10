# Privacy Policy

VooziraRemote is a remote access tool. It only shares a screen after the
person at that computer presses **Accept** for that session.

## Data handled during a session

- A randomly generated 9-digit session address and session tokens, used to
  pair the two computers through the relay server.
- Screen frames from the host computer, sent to the connected viewer.
- Mouse and keyboard input from the viewer, sent to the host.
- Basic connection metadata needed to operate the relay (such as timestamps
  and IP addresses in normal server logs).

## What the program does not do

- It does not record or store screen content.
- It does not run hidden: the window and session status are visible, and the
  host can disconnect at any time.
- It does not provide unattended access; every session needs Accept.
- It does not collect accounts, contacts, files, or browsing data.

## Relay server

Session data passes through the relay (`relay/relay.php`) only while the
session is active. Anyone running their own relay is responsible for their
own server logs and retention.

## Contact

Open an issue in this repository for privacy questions.
