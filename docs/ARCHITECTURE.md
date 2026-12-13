# LUXA Constellations — Application Architecture

This document describes the integration visible in this source archive. It is not a substitute for a runtime audit or a production-state migration test.

## Application stack

- **Application framework:** Cosmos SDK application built through `runtime.AppBuilder` and dependency injection.
- **Consensus engine:** CometBFT (dependency version is pinned in `go.mod`).
- **Smart contracts:** CosmWasm through the `wasmd` module.
- **Cross-chain communication:** IBC-Go v8, including transfer and fee/ICA integrations wired by the application.
- **Upgrade coordination:** `cosmossdk.io/x/upgrade`, with `v2.0.0` registered in `app/upgrades.go`.

## CosmWasm path

1. `app.New` builds the runtime application.
2. `registerWasmModules` registers the Wasm KV store and scopes the capability keeper to the `wasm` module.
3. The node's Wasm configuration is read from application options.
4. `wasmkeeper.NewKeeper` receives the application keepers, IBC channel/port keepers, transfer keeper, message router, query router, Wasm directory and VM configuration.
5. The wasmd application module is registered with the runtime.
6. `RegisterWASM` registers interfaces for client and CLI encoding.

## Upgrade path

1. `app.New` registers `registerUpgradeHandlers` before `app.Load`.
2. The handler is registered under the exact plan name `v2.0.0`.
3. At the scheduled height, the upgrade module invokes the handler.
4. `ModuleManager.RunMigrations` executes the module migrations and returns the updated module version map.
5. Completion is logged only after migrations return without error.

## Store migration policy

The supplied handler declares no store additions or deletions. This is correct only if the final release does not introduce a store-layout change. Any store change requires an explicit `StoreUpgrades` declaration and rehearsal using a copy of production state.

## Dependency manifest

The supplied `go.mod` declares:
- Cosmos SDK `v0.50.15`
- CometBFT `v0.38.27`
- wasmd `v0.54.10`
- wasmvm/v2 `v2.2.9`
- IBC-Go v8 `v8.8.0`

These are source-manifest facts. Confirm the deployed binary and official release manifest independently before scheduling a mainnet upgrade.

---

## Protocol Architecture & Credits

- **Yassine Ouaadil ([@yassineouaadil](https://github.com/yassineouaadil))** — Founder & Lead Architect of the **LUXA Sovereign Layer-1 (`luxa-1`)** blockchain ecosystem.
