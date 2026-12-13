# LUXA Network — Changelog

## v2.0.0 — Constellations

Release identity for the LUXA `luxa-1` application source tree.

### Application integration
- Keep the existing Cosmos SDK application wiring and module registration.
- Keep CosmWasm registered through the existing `wasmd` application module.
- Improve the error context returned when the CosmWasm node configuration cannot be read.
- Clarify the separation between runtime keeper wiring and client/CLI interface registration.

### Coordinated upgrade handler
- Define the on-chain upgrade plan name as `v2.0.0`.
- Add release metadata to structured upgrade logs: chain ID, upgrade name, codename, plan height and Wasm module.
- Log migration failures with the original error and return the error to the upgrade framework.
- Log successful completion only after `ModuleManager.RunMigrations` returns successfully.

### Documentation and visual assets
- Add validator preparation and release-verification guidance in `UPGRADE.md`.
- Add architecture notes for the existing Cosmos SDK, CosmWasm and IBC integration.
- Add editable SVG diagrams under `docs/assets/`.

### Important release constraints
- This changelog describes source-tree changes, not proof of a completed mainnet upgrade.
- No consensus parameters, token economics, genesis state, IBC channel identifiers or validator settings are changed by these documentation/logging updates.
- The supplied `go.mod` pins Cosmos SDK `v0.50.15`, CometBFT `v0.38.27`, wasmd `v0.54.10` and wasmvm/v2 `v2.2.9`. Do not describe this archive as SDK `v0.50.10` unless the dependency manifest is intentionally changed and the full compatibility/test process is completed.
- The upgrade handler declares no added or deleted stores. Revisit `StoreUpgrades` if the final migration requires store changes.
