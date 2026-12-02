# LUXA Network (`luxa-1`)

Reference information for the LUXA Network sovereign Layer 1 blockchain.

**Data freshness.** The validator set and IBC sections were updated on 2026-12-02 from the LUXA explorer. Chain parameters, supply and block-height figures were last checked against the public node on 2026-10-23 (latest block around height `22558`) and should be re-verified before being quoted as current. Each section states what it covers.

## Network Specifications

- **Chain ID:** `luxa-1`
- **Source release tag:** [`v1.0.0`](https://github.com/luxaecosystem/luxa-chain/tree/v1.0.0)
- **Bech32 account prefix:** `luxa`
- **Coin type (SLIP-0044):** `118`
- **Base denomination:** `uluxa` (1 LUXA = 1,000,000 `uluxa`)
- **Secondary asset:** `SHARD`, base denomination `ushard` (1 SHARD = 1,000,000 `ushard`)
- **Consensus:** CometBFT v0.38.12
- **Cosmos SDK:** v0.50.10
- **Wasm runtime dependency:** `wasmd` v0.50.0
- **Genesis time:** `2026-10-08T14:59:10Z`
- **Genesis configuration:** CosmWasm's `wasm` module is enabled.

The chain ID, consensus version, and genesis time were checked against the public node. SDK and Wasm dependency versions are from the `v1.0.0` source release.

## Public Endpoints

- **CometBFT RPC:** <https://rpc.luxaecosystem.xyz>
- **Cosmos REST API (LCD):** <https://api.luxaecosystem.xyz>
- **Ping.pub Explorer:** <https://explorer.luxaecosystem.xyz/luxa>
- **LUXA Explorer:** <https://luxaecosystem.xyz/explorer.html>
- **Official website:** <https://luxaecosystem.xyz>

## Assets and Supply

The [public bank supply endpoint](https://api.luxaecosystem.xyz/cosmos/bank/v1beta1/supply?pagination.limit=1000) reported the following values when checked on 2026-10-23 (the latest block was around height `22558`):

| Asset | Base denom | On-chain supply               | Display supply           |
| ----- | ---------- | ----------------------------- | ------------------------ |
| LUXA  | `uluxa`    | `1002500000000000 uluxa`      | 1,002,500,000 LUXA       |
| SHARD | `ushard`   | `10006000000000000000 ushard` | 10,006,000,000,000 SHARD |

**LUXA has a fixed maximum supply of 1,002,500,000 LUXA.** Chain inflation is 0% (see Staking Parameters), so no new LUXA is created beyond this amount. Anyone can verify the total supply at any time through the public supply endpoint above.

The project documents an application-level conversion/forging rate of **10,000 SHARD = 1 LUXA**. This should not be interpreted as a native consensus-level exchange rate or a guaranteed on-chain swap.

## Staking Parameters

Values read from the node on 2026-10-23 (latest block around height `22558`):

| Parameter               | Value   |
| ----------------------- | ------- |
| Inflation               | 0%      |
| Unbonding time          | 21 days |
| Double-sign slashing    | 5%      |
| Downtime slashing       | 1%      |
| Downtime window         | 100 blocks, minimum 50% signed |
| Downtime jail duration  | 10 minutes |
| Maximum validators      | 100     |

## Validators

Validator set as shown by the LUXA explorer on 2026-12-02: **18 validators**. All listed validators show the 168h probation check as OK. Eleven validators each hold roughly 1.4M to 1.9M LUXA of voting power; the remaining seven hold 10 LUXA or less.

| Rank | Moniker | Voting power (LUXA) | Commission | Website |
| ---- | ------- | ------------------- | ---------- | ------- |
| 1    | Luqman        | 1,830,656 | 10% | <https://luxaecosystem.xyz> |
| 2    | CodeBlockLabs | 1,925,009 | 10% | <https://codeblocklabs.com> |
| 3    | OneNov        | 1,905,759 | 10% | <https://onenov.xyz> |
| 4    | NodeSafe      | 1,905,759 | 10% | <http://explorer.nodesafe-app.xyz> |
| 5    | Vinjan.Inc    | 1,849,152 | 10% | <https://vinjan-inc.com> |
| 6    | Raqeem        | 1,794,226 | 10% | <https://luxaecosystem.xyz> |
| 7    | Chicharito    | 1,400,008 | 10% | <https://node9x.com> |
| 8    | Vicky_Pulsican | 1,400,009 | 10% | <https://gf1infra.online> |
| 9    | dnsarz        | 1,386,005 | 10% | <https://dnsarz.net> |
| 10   | UTSA          | 1,400,005 | 10% | <https://utsa.gitbook.io/services> |
| 11   | ValidatorSG   | 1,386,005 | 10% | <https://www.validatorsg.com> |
| 12   | AlxVoy ⚡ ANODE.TEAM | 10 | 10% | <https://anode.team> |
| 13   | Sr20de        | 9  | 10% | <https://sr20de.xyz> |
| 14   | mojo          | 9  | 10% | <https://luxaecosystem.xyz> |
| 15   | PureNodes     | 9  | 5%  | <https://github.com/AnnaSot83> |
| 16   | airSintez     | 9  | 10% | <https://airsintez.gitbook.io/services> |
| 17   | luxa-validator | 9 | 10% | <https://luxaecosystem.xyz> |
| 18   | VALIDARIOS    | 5  | 5%  | <https://validarios.com> |

Voting power is spread across eleven validators, none of which holds more than about 10.5% of the voting power shown by the explorer. Four validators list the LUXA website (Luqman, Raqeem, mojo, luxa-validator); the two with significant power (Luqman and Raqeem) together hold about 20% of the voting power listed above. Voting power changes with delegations, so check the live values before relying on this table.

Independent verification of the validator set can be done with `luxad q staking validators` against the public endpoints.

### Raqeem

- **Account address:** `luxa1qgx524exntta5r22knd9e78k5vyehhl46xprty`
- **Operator address:** `luxavaloper1qgx524exntta5r22knd9e78k5vyehhl4j2vskq`
- **Hex address:** `BE89691113B143F695D7AC35FE88086D7AAD8522`
- **Consensus address:** `luxavalcons1h6ykjygnk9pld9wh4s6lazqgd4a2mpfz5jqx6f`
- **Consensus public key:** `{"@type":"/cosmos.crypto.ed25519.PubKey","key":"Rje/KiQRcFVyTJBDayloPFP/LjVgnHje2GbArmlM3z4="}`

### Luqman

- **Account address:** `luxa13h4u8hrc5v3md6q20xultre44vqtr822cxs88z`
- **Operator address:** `luxavaloper13h4u8hrc5v3md6q20xultre44vqtr822s2a56x`
- **Hex address:** `03BF5910C09FA81CBA3E6EC67D005EF8CB0DB1C9`
- **Consensus address:** `luxavalcons1qwl4jyxqn75pew37dmr86qz7lr9smvwf0lulxw`
- **Consensus public key:** `{"@type":"/cosmos.crypto.ed25519.PubKey","key":"mc0kw77PZq2et0iKu6sqkn7s9OO0F1AQKBwBoPHXzyY="}`

## IBC Bridges

Four ICS-20 (`transfer`) channels are reported as `STATE_OPEN` by the LUXA explorer (checked on 2026-12-02). All channels use version `ics20-1` and `ORDER_UNORDERED` ordering.

| Parameter            | Osmosis                         | Cosmos Hub                      | Celestia                        | Noble                           |
| -------------------- | ------------------------------- | ------------------------------- | ------------------------------- | ------------------------------- |
| Counterparty chain   | `osmosis-1`                     | `cosmoshub-4`                   | `celestia`                      | `noble-1`                       |
| LUXA channel         | `channel-1`                     | `channel-2`                     | `channel-3`                     | `channel-4`                     |
| Counterparty channel | `channel-111100`                | `channel-1941`                  | `channel-709`                   | `channel-640`                   |
| Port                 | `transfer`                      | `transfer`                      | `transfer`                      | `transfer`                      |
| LUXA connection      | `connection-1`                  | `connection-2`                  | `connection-3`                  | `connection-4`                  |
| Counterparty connection | `connection-11099`           | `connection-1313`               | `connection-118`                | `connection-219`                |
| LUXA light client    | `07-tendermint-4`               | `07-tendermint-5`               | `07-tendermint-6`               | `07-tendermint-7`               |
| IBC path of `uluxa`  | `transfer/channel-111100/uluxa` | `transfer/channel-1941/uluxa`   | `transfer/channel-709/uluxa`    | `transfer/channel-640/uluxa`    |

### IBC denoms of LUXA on the counterparty chains

The IBC denom is `ibc/` followed by the uppercase SHA-256 hash of the IBC path.

| Chain      | LUXA denom |
| ---------- | ---------- |
| Osmosis    | `ibc/8965A5F178427372659F3DD28D1F40770A905038A48DFB5D9C3800A5D81BE5DD` |
| Cosmos Hub | `ibc/36D60CB051F8068F30CB57A356C5FF15ABAF9A25DD2AD91BCD40A81056F05E8A` |
| Celestia   | `ibc/1A7C0CB0CE5A46EDFDABB16940EE8F2CA355AF8D48C37ECF52AD2EC669355549` |
| Noble      | `ibc/7B1C63A97050D37EFF7B06F2E073D62AF2D8483C7F689A1B495ECE1D7D144EA1` |

The Osmosis and Cosmos Hub denoms were observed on-chain. The Celestia and Noble denoms were derived from the IBC path with the same hash method and match the method that reproduces the first two; confirm them on the counterparty chain after the first transfer.

### Light client parameters

Tendermint light clients on LUXA (explorer data, 2026-12-02). Trust level is 2/3, frozen height is `0/0`, and updates after expiry and after misbehaviour are allowed on all four clients. The upgrade path is `upgrade, upgradedIBCState`.

| Counterparty | Trusting period | Unbonding period | Max clock drift | Latest client height |
| ------------ | --------------- | ---------------- | --------------- | -------------------- |
| Osmosis      | 10 days         | 14 days          | ~1.08 min       | 1-76721531           |
| Cosmos Hub   | 14 days         | 21 days          | 60 s            | 4-34126017           |
| Celestia     | 10 days         | 14 days          | ~1.08 min       | 0-16430230           |
| Noble        | 14 days         | 21 days          | ~1.08 min       | 1-65068496           |

### LUXA <-> Osmosis

- **Test transfer:** [`F3228216EA18C2599ADB0BFFEF37B886FF1D469B6669280BFD986CDD23C625A0`](https://www.mintscan.io/osmosis/tx/F3228216EA18C2599ADB0BFFEF37B886FF1D469B6669280BFD986CDD23C625A0) (Osmosis block #73,021,145)

### LUXA <-> Cosmos Hub

- **Test transfer:** [`596D09329815E09A69BA851E061CD6F7AFB69BD5F0E1C9E2835C87A20644F78B`](https://www.mintscan.io/cosmos/tx/596D09329815E09A69BA851E061CD6F7AFB69BD5F0E1C9E2835C87A20644F78B) (Cosmos Hub block #33,538,905)
- **Asset page:** [Mintscan](https://www.mintscan.io/cosmos/assets/ibc/36D60CB051F8068F30CB57A356C5FF15ABAF9A25DD2AD91BCD40A81056F05E8A)
- **Relayer signer on Cosmos Hub:** `cosmos1n2udk7p3qxeqywrg7nk5ldq28dwjclh0h532te`

### Manual IBC transfers (Keplr, Advanced IBC Transfer)

| Direction            | Destination chain | Source channel (from LUXA) | Source channel (return path) |
| -------------------- | ----------------- | -------------------------- | ---------------------------- |
| LUXA -> Osmosis      | Osmosis           | `channel-1`                | `channel-111100`             |
| LUXA -> Cosmos Hub   | Cosmos Hub        | `channel-2`                | `channel-1941`               |
| LUXA -> Celestia     | Celestia          | `channel-3`                | `channel-709`                |
| LUXA -> Noble        | Noble             | `channel-4`                | `channel-640`                |

IBC transfers rely on a relayer being online. Transfers can stay pending if no relayer is running, so check the relayer status before sending a large amount. Values of an IBC-wrapped LUXA on another chain depend on that chain's own markets and are not guaranteed by this document.

## Governance

The Raqeem Council and ministerial reserve are described in project materials. On-chain multisig addresses and their relationship to any reserve should be independently verified before treating them as confirmed protocol properties.

## P2P Peer

The following peer ID and address were checked against the public RPC node on 2026-10-23. The P2P port was reachable during verification; peer availability is not guaranteed.

Add to `~/.luxa/config/config.toml`:

```
persistent_peers = "c6eb98f7a65a5fd23ef5c9004d792ec9a8e0b803@51.170.130.74:26656"
```

## Build from Source

### Prerequisites

- Go 1.25.0 (as declared by the `v1.0.0` source release)
- Make
- GCC or another supported C compiler

### Build and install

```
git clone https://github.com/luxaecosystem/luxa-chain.git
cd luxa-chain
git checkout v1.0.0
make install
```

Verify the installed binary:

```
luxad version --long
```

## Wallets

- **Keplr:** LUXA Network configuration is available in the [Keplr chain registry](https://github.com/chainapsis/keplr-chain-registry/blob/main/cosmos/luxa.json).
- **LUXA Vault ("Spider's Nest"):** [Chrome Web Store listing](https://chromewebstore.google.com/detail/luxa-vault-%E2%80%94-spiders-nest/jfhaclclifggggclkpeakpgddohpdbmm).
- **Leap:** Cosmos wallet support may require adding the network manually; check Leap's current network support before use.

## Contact and Security

- **Email:** [info@luxaecosystem.xyz](mailto:info@luxaecosystem.xyz)
- **Website:** <https://luxaecosystem.xyz>
- **Vulnerability reports:** please do not open a public issue. Write privately to [info@luxaecosystem.xyz](mailto:info@luxaecosystem.xyz).

Always verify official links on the [official verification page](https://luxaecosystem.xyz/official-verification.html). The team will never ask for your seed phrase.
