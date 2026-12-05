#!/usr/bin/env bash

set -euo pipefail

RELEASE_SIGNING_KEY="6E0A732DA389BD84A94671A950DECCC1CAFDD9B6"
RELEASE_SIGNING_KEY_FNAME="docs/docs/developer/crypto/package-signing-2026-12-05.asc"
VERSION="$(printf '%s' "$(cat VERSION)")"
GIT_VERSION="$(git describe --tags --dirty=-dev --always)"
TARGET="./var/${GIT_VERSION}"

echo "Releasing ${GIT_VERSION}"

if [[ "${VERSION}" != "${GIT_VERSION#v}" ]]; then
	echo "[!] VERSION file has ${VERSION} but it does not match ${GIT_VERSION}. I hope you know what you're doing."
fi

rm -rf "${TARGET}" || :

go tool yeet --package-dest-dir "${TARGET}"
cp "${RELEASE_SIGNING_KEY_FNAME}" "${TARGET}"

cd "${TARGET}"

rm DIGEST.* || :

FILES=(*)

b2sum --tag "${FILES[@]}" >>DIGEST.b2sum
sha256sum --tag "${FILES[@]}" >>DIGEST.sha256
sha512sum --tag "${FILES[@]}" >>DIGEST.sha512

# Alert the user
paplay /usr/share/sounds/freedesktop/stereo/alarm-clock-elapsed.oga || printf '\a' || :

gpg --local-user "${RELEASE_SIGNING_KEY}" --clearsign DIGEST.b2sum
gpg --local-user "${RELEASE_SIGNING_KEY}" --clearsign DIGEST.sha256
gpg --local-user "${RELEASE_SIGNING_KEY}" --clearsign DIGEST.sha512

echo "Release assets are in ${TARGET}. Here's hoping nothing breaks! Good luck."
