# Creating a new Anubis release

As of v1.29.0, Anubis uses the following release process:

- Create a release branch (`release/v${VERSION}`) and edit the following files:
  - `VERSION` - Bump plaintext version number.
  - `package.json` - Bump version to match `VERSION`.
- Run `npm install` to refresh the frozen version in `package-lock.json`.
- Edit the `CHANGELOG` to reformat everything and move current release notes to its own second-level header.
- Commit changes with the release key.
- Push to GitHub to ensure the correct signature.
- Tag with the release tag (must match `VERSION` and `package.json`).
- Push tags to GitHub.
- Run `npm run release` to generate the non-docker assets.
- While that is running, open browser and create the release in GitHub's UI.
- When the script is done (and the three yubikey presses are complete), manually upload release assets to GitHub.
- Publish the release, triggering CI to build the docker images.
- Run manual validation on Ubuntu, RHEL, and Windows hosts.
- Pray nothing breaks.
