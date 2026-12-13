# LUXA Network — Constellations v2.0.0

This source package is a branded, documentation-enhanced preparation build for `luxa-1`.

- Chain ID: `luxa-1`
- Upgrade plan name: `v2.0.0`
- Codename: `Constellations`
- Native base denomination: `uluxa`
- Wallet identity: Spider Vault

## Terminal identity
When the node is launched with `luxad start`, the CLI displays a compact LUXA Constellations banner using ANSI terminal colors. The original visual assets are included in `docs/assets/branding/` for documentation and release materials. The terminal banner is text-based so it works in standard SSH terminals without image-rendering utilities or extra runtime dependencies.

## Start here
- [Network overview](readme.md)
- [Application architecture](docs/ARCHITECTURE.md)
- [Validator upgrade guide](UPGRADE.md)
- [Changelog](CHANGELOG.md)
- [SVG technical diagrams](docs/assets/)

## Build and test
```bash
go version
go mod verify
go test ./...
make install
```

Run these checks in a controlled development environment first. This archive is not evidence of a successful mainnet migration and must not be deployed until the release commit, upgrade height, state migration plan and validator coordination have been approved.

## Dependency versions in this archive
The supplied `go.mod` pins Cosmos SDK `v0.50.15`, CometBFT `v0.38.27`, wasmd `v0.54.10`, wasmvm/v2 `v2.2.9`, and IBC-Go v8 `v8.8.0`. These versions differ from the SDK `v0.50.10` mentioned in earlier planning notes; use the actual manifest and deployed binary as the source of truth.
