# PDG-X — Programmable Digital Gold
## This is just a research idea.##
**Status:** experimental research prototype. **Network:** `pdgx-testnet-1`.

PDG-X explores an independent Layer 1 ledger for representing claims against allocated physical gold. The current code is a local genesis-configuration validator only. It is not a blockchain, does not connect to CometBFT, does not hold gold, and does not issue a public token.

## Founding parameters

- Chain ID: `pdgx-testnet-1`
- Proposed asset: PDG
- Proposed denomination: 1 PDG represents 1 gram of fine gold
- Accounting unit: microgram (1 gram = 1,000,000 micrograms)
- Initial simulated supply: 10,000 PDG = 10,000,000,000 micrograms
- Issuance: disabled
- Real-gold connection: disabled
- Consensus research direction: CometBFT
- Application language: Go

All reserve and supply values in this prototype are simulation fixtures, not evidence of physical gold or a financial product.

## Safety invariant

The prototype rejects a genesis configuration when:

`total_supply_micrograms > eligible_gold_micrograms`

Accounting uses unsigned integer micrograms, not floating-point arithmetic. A future production design would also need independently verified custody, legal title, encumbrance checks, regular audits, redemption rules, and external security review. Software cannot prove that physical gold exists or is unencumbered.

## Run

Requires Go 1.23 or later.

```sh
go test ./...
go run ./cmd/pdgx
```

## Current scope

- Validate the proposed chain ID and PDG ticker.
- Enforce the reserve ceiling for simulated genesis data.
- Refuse genesis configurations that enable issuance or claim a real-gold connection.

## Not implemented yet

- CometBFT ABCI application or validator network
- Persistent accounts, transfers, reserve registry, attestations or issuance
- Wallets, custody integrations, redemption, governance or post-quantum migration

See [docs/ROADMAP.md](docs/ROADMAP.md) for staged research work.

## Research and licensing

This repository is an open research project licensed under Apache-2.0. Nothing here is an offer to sell, buy, redeem, or invest in gold or tokens.