# LUXA Network — Validator Upgrade Guide

## Release identity

| Field | Value |
|---|---|
| Network | LUXA Sovereign Layer-1 |
| Chain ID | `luxa-1` |
| Upgrade plan name | `v2.0.0` |
| Codename | Constellations |
| Native base denomination | `uluxa` |
| Display asset | `$LUXA` |
| Wallet | Spider Vault |
| Smart-contract module | CosmWasm (`wasm`) |

The upgrade plan name is case-sensitive and must match `UpgradeName` in `app/upgrades.go`.

## Before the upgrade

1. Confirm the official governance proposal and the approved upgrade height.
2. Confirm the release tag/commit published by the LUXA core team. Do not assume a tag exists merely because the version is written in this document.
3. Review the release notes and compare the source commit with the currently deployed binary.
4. Back up the validator's node home and database using the operator's established, tested backup procedure.
5. Verify available disk space, build dependencies, system service configuration and access to the correct chain data.
6. Coordinate with the LUXA core team and other validators. Do not independently change consensus or application parameters.

## Build in advance

Run these commands in a separate build directory. Replace the repository URL or checkout reference only if the official release announcement specifies a different source.

```bash
git clone https://github.com/luxaecosystem/luxa-chain.git luxa-chain-v2
cd luxa-chain-v2

# Use the exact commit/tag approved and published by the LUXA core team.
git checkout v2.0.0

go version
go mod verify
make install

luxad version --long
```

Record the output of `git rev-parse HEAD` and `luxad version --long` so the binary can be traced to its source.

## At the approved upgrade height

- Keep the currently running validator binary in place until the chain reaches the governance-approved upgrade height and the node reports the expected upgrade halt.
- Confirm the halt is for the exact plan name `v2.0.0`.
- Install/start the new binary only according to the official coordinated release instructions.
- Do not edit `upgrade-info.json`, skip the upgrade height, or alter the upgrade plan unless the core team publishes an explicit recovery procedure.
- Monitor the node logs and confirm the upgrade handler reports migration completion.
- Confirm the node catches up and participates in consensus before considering the validator fully operational.

## Post-upgrade checks

Use the chain's official RPC/LCD endpoints and the commands supported by the released `luxad` binary to verify:

- node is synced and producing/committing blocks;
- chain ID remains `luxa-1`;
- application version matches the approved release;
- staking, governance, bank and distribution queries work;
- CosmWasm module queries and contract interactions work;
- existing IBC clients, connections and transfer channels remain healthy;
- validator signing status and missed-block counters are normal.

Do not rely on a successful process start alone as proof that the chain upgrade is healthy.

## Recovery and support

Do not improvise a rollback on a live consensus network. A rollback, state restore, height skip or coordinated halt must follow a recovery procedure published by the LUXA core team and agreed by validators. Preserve logs, the exact binary version, commit hash and relevant upgrade error messages when requesting support.

## Release-specific implementation notes

- `app/wasm.go` retains the existing wasmd keeper and module wiring. It does not itself upgrade the Wasm VM or change contract execution rules.
- `app/upgrades.go` runs the module migrations registered by the application's module manager.
- The supplied source declares an empty `StoreUpgrades` set. If the final release adds, renames or deletes a KV store, that declaration must be updated and tested against a copy of production state.
- The source archive's `go.mod` pins Cosmos SDK `v0.50.15`, CometBFT `v0.38.27`, wasmd `v0.54.10` and wasmvm/v2 `v2.2.9`. Verify these against the actual production binary and the approved release manifest before deployment.
- No target height is included here because it must come from the approved on-chain governance plan.
