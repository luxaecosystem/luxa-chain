# Security Policy

The **LUXA Ecosystem** team takes the security and integrity of the **LUXA Network (`luxa-1`)**, its validator infrastructure, IBC relayers, and smart contracts seriously. We appreciate the efforts of security researchers and the community in responsibly disclosing vulnerabilities.

---

## Supported Versions

Only the latest production release running on mainnet (`luxa-1`) is actively supported with security updates:

| Version | Mainnet Chain ID | Supported |
| :--- | :--- | :--- |
| `v2.0.0` (`Constellations` — Block `720000`) | `luxa-1` | :white_check_mark: Yes |
| `v1.0.x` (Active until Block `720000`) | `luxa-1` | :white_check_mark: Yes |
| `< v1.0.0` | Testnet / Devnet | :x: No |

---

## Reporting a Vulnerability (Responsible Disclosure)

If you discover a potential security vulnerability in `luxad`, our Cosmos SDK / CometBFT configuration, CosmWasm contracts, or official ecosystem tooling, **please do not open a public GitHub issue or disclose it publicly** until a fix has been coordinated and deployed across validators.

### Preferred Reporting Channels

1. **GitHub Private Vulnerability Reporting (Recommended):**
  - Navigate to the [**Security Advisories**](https://github.com/luxaecosystem/luxa-chain/security/advisories) tab of this repository and click **"Report a vulnerability"**.
2. **Direct Security Email:**
  - Send an email to **`info@luxaecosystem.xyz`** with the subject prefix `[SECURITY]`.

### What to Include in Your Report

To help us triage and reproduce the issue quickly, please include:
- A clear description of the vulnerability and its potential impact on consensus, state execution, or node availability.
- Affected component(s) and version (`luxad` version, Cosmos SDK / CometBFT / IBC-Go dependency).
- Step-by-step reproduction instructions or proof-of-concept (please test only against a local node/devnet, **never against live `luxa-1` mainnet nodes**).
- Any suggested mitigation or upstream advisory references (e.g., GHSA / CVE).

---

## Response & Disclosure Timeline

- **Acknowledgment:** Within **48 hours** of receiving your report.
- **Initial Triage & Severity Assessment:** Within **3–5 business days**.
- **Coordinated Patch & Validator Upgrade:** Once a fix is verified, we will coordinate a halt/upgrade height with `luxa-1` validators before publishing a public security advisory.

---

## Scope & Safe Harbor

- **In Scope:** `luxaecosystem/luxa-chain` (`luxad`), official genesis/upgrade configurations, and LUXA smart contracts.
- **Out of Scope:** Denial-of-Service (DoS/DDoS) attacks against public RPC/REST/gRPC endpoints, phishing, or automated stress-testing on `luxa-1` mainnet.

---

## Security Hall of Fame

- **Benjamin Hyo-keun Oh ([@benjioh5](https://github.com/benjioh5))** — Responsible disclosure of upstream dependency vulnerabilities (`CosmWasm`, `ibc-go`, and `CometBFT`) resolved in the **`v2.0.0` (Constellations)** mainnet upgrade.

### Node & Infrastructure Security

- **simohamed mohtaram ([@simohamedmohtaram-star](https://github.com/simohamedmohtaram-star))** — Validator node hardening, server infrastructure security, and operational resilience for **LUXA Network (`luxa-1`)**.

Thank you for helping keep **LUXA Network** secure.
