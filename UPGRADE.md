# LUXA Mainnet Upgrade Guide — `v2.0.0` (`Constellations`)

This document provides an operational runbook for **LUXA Network (`luxa-1`)** validators and full-node operators upgrading from `v1.0.0` to **`v2.0.0` (`Constellations`)**.

> **Operational warning:** Do **not** replace the running `luxad` binary or `libwasmvm.x86_64.so` before the chain reaches the approved upgrade height and halts. Installing or starting the new binary early may cause the node to become incompatible with the network.

## Upgrade Parameters

| Parameter | Value |
| :--- | :--- |
| **Chain ID** | `luxa-1` |
| **Upgrade plan name** | `v2.0.0` (`Constellations`) |
| **Governance proposal** | `#3` (`MsgSoftwareUpgrade`) |
| **Target halt height** | `720000` |
| **CometBFT** | `v0.38.27` |
| **Cosmos SDK** | `v0.50.15` |
| **wasmd** | `v0.54.10`* |
| **wasmvm** | `v2.2.9` |
| **IBC-Go** | `v8.8.0` |
| **Official release** | [LUXA `v2.0.0`](https://github.com/luxaecosystem/luxa-chain/releases/tag/v2.0.0) |

\* **Version note:** An earlier draft of this runbook listed `wasmd v0.54.0`. The repository manifest previously inspected for this release listed `wasmd v0.54.10`. Confirm the release tag, `go.mod`, and published binary metadata before operating; the release artifacts and approved source commit are authoritative.

---

## 1. Pre-stage Release Artifacts (Before the Halt)

Download the official Linux AMD64 release artifacts into a staging directory while your existing node continues operating.

```bash
mkdir -p "$HOME/luxa-v2-stage"
cd "$HOME/luxa-v2-stage"

BASE_URL="https://github.com/luxaecosystem/luxa-chain/releases/download/v2.0.0"

curl -fL --progress-bar -o luxad "$BASE_URL/luxad"
curl -fL --progress-bar -o libwasmvm.x86_64.so "$BASE_URL/libwasmvm.x86_64.so"
curl -fL --progress-bar -o SHA256SUMS.txt "$BASE_URL/SHA256SUMS.txt"

# Verify all files listed in the publisher's checksum manifest.
sha256sum -c SHA256SUMS.txt

chmod 0755 luxad
```

Do not proceed if a download fails or any checksum reports a mismatch. Obtain the files again from the official release page and investigate before continuing.

**Reference `luxad` SHA256 supplied with this runbook:**

```text
d217f2ba4081e00729ac7bd9841645b285fe18416e1c66e8a89aadb0e5636e9a
```

Treat this value as a reference only. Confirm it against the official `SHA256SUMS.txt` for the exact release before relying on it.

Official release assets:  
https://github.com/luxaecosystem/luxa-chain/releases/tag/v2.0.0

---

## 2. Wait for the Upgrade Halt

Keep the existing `v1.0.0` node running until it reaches the governance-approved halt height.

Proceed only after the node reports the scheduled upgrade error, such as:

```text
UPGRADE "v2.0.0" NEEDED
```

Confirm that the reported height is `720000` and that the chain has halted for the expected upgrade. If the plan name or height differs, stop and consult the approved governance proposal and release instructions.

---

## 3. Install the New Binary and Library

The following example assumes:

- The service is named `luxad`.
- The binary is installed at `/usr/local/bin/luxad`.
- The shared library is installed at `/usr/local/lib/libwasmvm.x86_64.so`.
- The staging directory is `$HOME/luxa-v2-stage`.

**Adjust these paths and the service name to match your host before running the commands.** Keep a backup of the previous binary and library.

```bash
set -euo pipefail

STAGE_DIR="$HOME/luxa-v2-stage"
BINARY_PATH="/usr/local/bin/luxad"
LIBRARY_PATH="/usr/local/lib/libwasmvm.x86_64.so"
SERVICE_NAME="luxad"

# Re-check the staged release before installation.
cd "$STAGE_DIR"
sha256sum -c SHA256SUMS.txt

# Stop the service after the chain has halted for the upgrade.
sudo systemctl stop "$SERVICE_NAME"

# Back up the currently installed binary and library, if present.
sudo cp -a "$BINARY_PATH" "${BINARY_PATH}.v1.bak"
if [ -f "$LIBRARY_PATH" ]; then
  sudo cp -a "$LIBRARY_PATH" "${LIBRARY_PATH}.v1.bak"
fi

# Install the release library and refresh the dynamic linker cache.
sudo install -m 0644 "$STAGE_DIR/libwasmvm.x86_64.so" "$LIBRARY_PATH"
sudo ldconfig

# Install the v2.0.0 binary.
sudo install -m 0755 "$STAGE_DIR/luxad" "$BINARY_PATH"

# Check the installed binary version before restarting.
"$BINARY_PATH" version --long

# Restart the node and follow its logs.
sudo systemctl start "$SERVICE_NAME"
sudo journalctl -u "$SERVICE_NAME" -f -o cat
```

If your installation uses a different library directory, service manager, binary path, or deployment method, follow the configuration used by your node. Do not blindly run the example unchanged.

---

## 4. Post-upgrade Verification

Check that the node is connected to the expected network, is syncing, and is progressing after restart.

```bash
luxad status 2>&1 | jq '{
  node_info: .NodeInfo.moniker,
  network: .NodeInfo.network,
  latest_block: .SyncInfo.latest_block_height,
  catching_up: .SyncInfo.catching_up
}'
```

Verify all of the following:

- The reported network is `luxa-1`.
- The node is progressing beyond the upgrade height.
- `catching_up` eventually becomes `false` for a fully synchronized node.
- The validator is signing blocks when it is expected to be active.
- Logs do not show repeated upgrade, database, Wasm, or consensus errors.

Use your validator monitoring and the official network explorer to confirm that the chain has resumed normally.

---

## 5. Troubleshooting and Safety

- **Checksum mismatch:** Do not install the files. Re-download from the official release and verify again.
- **Unexpected halt height or plan name:** Do not proceed until the governance-approved plan is confirmed.
- **Missing shared library or loader error:** Check the library path, file permissions, and `ldconfig` configuration.
- **Node fails to start:** Preserve logs and the data directory. Do not delete or reset chain data as a first response.
- **Consensus or application errors:** Coordinate with the LUXA Core Development Team before attempting recovery.

Never copy a validator's private validator key, node key, or signing state as part of a routine binary upgrade.

---

## Release and Network References

- [LUXA `v2.0.0` release assets](https://github.com/luxaecosystem/luxa-chain/releases/tag/v2.0.0)
- [Governance Proposal #3](https://explorer.luxaecosystem.xyz/luxa/gov/3)
- [LUXA source repository](https://github.com/luxaecosystem/luxa-chain)

---

**LUXA CORE DEVELOPMENT TEAM**  
*Build. Connect. Grow.*
