#!/usr/bin/env bash
set -euo pipefail

VERSION="v2.0.0"
BASE_URL="https://github.com/luxaecosystem/luxa-chain/releases/download/${VERSION}"
STAGE_DIR="${1:-$HOME/luxa-v2-stage}"

echo "==> Preparing LUXA ${VERSION} (Constellations) artifacts in: ${STAGE_DIR}"
mkdir -p "${STAGE_DIR}"
cd "${STAGE_DIR}"

for asset in luxad libwasmvm.x86_64.so SHA256SUMS.txt; do
  echo "==> Downloading ${asset}"
  curl -fL --retry 3 --retry-delay 2 --progress-bar \
    -o "${asset}" "${BASE_URL}/${asset}"
done

echo "==> Verifying SHA256 checksums..."
sha256sum -c SHA256SUMS.txt

chmod 0755 "${STAGE_DIR}/luxad"

echo
echo "Success: ${VERSION} release assets were downloaded and verified."
echo "Staging directory: ${STAGE_DIR}"
echo "Keep the currently running node unchanged until the chain halts"
echo "at the governance-approved upgrade height and reports:"
echo 'UPGRADE "v2.0.0" NEEDED'
