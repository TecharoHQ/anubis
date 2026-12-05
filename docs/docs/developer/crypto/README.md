# Cryptography assets for the Anubis project

Anubis is a high profile project that has unique operational security concerns as compared to the rest of the industry. As such, all release assets, release commits, and release tags are signed with GPG using the key [`package-signing-2026-12-05.asc`](./package-signing-2026-12-05.asc).

This lives on a Yubikey 5C NFC on the lead developer Xe Iaso's keyring.

Past releases were signed with the following keys:

- [`package-signing-2025-04-18.asc`](./package-signing-2025-04-18.asc)

Additionally, the [root key](./root-key.asc) is used as a root of trust from which other keys are signed.

This README is signed with the current and root keys.

## Fingerprint table

| Key name                                                       | Fingerprint                                |
| :------------------------------------------------------------- | :----------------------------------------- |
| [Root key](./root-key.asc)                                     | `89AD2E5A635AB819694005E6538D4D2309CCC2EC` |
| [Package Signing 2025-04-18](./package-signing-2025-04-18.asc) | `833F64161167B501058C394756375DA2DF02ABFF` |
| [Package Signing 2026-12-05](./package-signing-2026-12-05.asc) | `6E0A732DA389BD84A94671A950DECCC1CAFDD9B6` |

## Rotation policy

Due to the extreme difficulty of rotating keys in the GPG ecosystem, we are going to rotate keys as infrequent as possible. New keys will be announced via [@techaro.lol on Bluesky](https://bsky.app/profile/techaro.lol) and via the Anubis bug tracker.
