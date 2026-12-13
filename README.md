# 🪐 LUXA NETWORK
## CONSTELLATIONS — v2.0.0

**Build. Connect. Grow.**

Welcome to the official technical documentation of **LUXA Network**, a sovereign Layer-1 blockchain built on the Cosmos SDK.

**Constellations v2.0.0** represents an important evolution of the LUXA core infrastructure, bringing together CosmWasm smart contracts, IBC interoperability and the Cosmos ecosystem.

---

## 🌌 Network Identity

| Parameter | Value |
|---|---|
| Network | LUXA Mainnet |
| Chain ID | `luxa-1` |
| Release | `v2.0.0` |
| Codename | `Constellations` |
| Native denomination | `uluxa` |
| Wallet | Spider Vault |
| Smart contracts | CosmWasm v2 |
| Consensus | CometBFT |

## ⚙️ Core Technology Stack

The v2.0.0 source package specifies the following core dependencies:

| Component | Version |
|---|---|
| Cosmos SDK | `v0.50.15` |
| CometBFT | `v0.38.27` |
| wasmd | `v0.54.10` |
| wasmvm/v2 | `v2.2.9` |
| IBC-Go | `v8.8.0` |

## 🛰️ Explore the Architecture

Technical diagrams illustrate the main components and infrastructure of LUXA.

### Network Architecture

![LUXA Network Architecture](assets/luxa-architecture.svg)

### CosmWasm Smart Contracts

![LUXA CosmWasm Architecture](assets/luxa-cosmwasm.svg)

### Inter-Blockchain Communication

![LUXA IBC Architecture](assets/luxa-ibc.svg)

### Upgrade Architecture

![LUXA Upgrade Flow](assets/luxa-upgrade-flow.svg)

### Validator Infrastructure

![LUXA Validator Architecture](assets/luxa-validators.svg)

---

## 💻 Terminal Identity

The LUXA Constellations release includes a branded terminal identity for the `luxad start` command.

The text-based banner uses ANSI terminal colors and is designed to work in standard SSH environments without image-rendering utilities or additional runtime dependencies.

Original visual branding assets are maintained in:

`docs/assets/branding/`

## 📚 Documentation Hub

**Start exploring the LUXA technical documentation:**

- [Network Overview](../README.md)
- [Application Architecture](ARCHITECTURE.md)
- [Validator Upgrade Guide](../UPGRADE.md)
- [Release Changelog](../CHANGELOG.md)
- [Technical SVG Assets](assets/)

## 🛠️ Build and Development

Requirements and dependency availability should be checked before building.

```bash
go version
go mod verify
go test ./...
make install
```

Run these commands in a controlled development environment before considering any production deployment.

## 🔐 Release and Mainnet Safety

This documentation describes the source package and its intended architecture. It does not independently establish that a mainnet upgrade has been completed successfully.

Before deployment, verify:

- The approved release commit and binary checksums.
- The governance-approved upgrade height.
- The required state migrations.
- Validator coordination and upgrade readiness.
- Compatibility between the source code and deployed network binary.

**Always use the actual repository manifest and approved release artifacts as the source of truth.**

---

## 🪐 The LUXA Ecosystem

LUXA is built around an interconnected ecosystem of blockchain infrastructure, smart contracts, cross-chain connectivity and non-custodial wallet technology.

**One Network. One Community. One Constellation.**

**LUXA CORE DEVELOPMENT TEAM**

*Build. Connect. Grow.*
