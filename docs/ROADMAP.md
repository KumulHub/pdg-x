# PDG-X research roadmap

This is a proposed sequence, not a statement that these milestones have been completed.

1. **Protocol specification:** define state, integer units, transaction validity, reserve attestations and failure behaviour.
2. **Go state machine:** accounts, transfers, reserve records and deterministic state transitions.
3. **CometBFT integration:** implement and test an ABCI application; then run a four-validator local testnet.
4. **Simulated reserve workflow:** model custodian, assayer and auditor attestations; require all three before reserve eligibility.
5. **Issuance controls:** keep issuance disabled by default; design explicit governance-authorised issuance and burn rules.
6. **Threat modelling and tests:** adversarial tests, validator faults, state invariants, recovery and reproducible builds.
7. **Independent review:** external protocol, cryptography, legal and custody review before any real-world pilot.

## Non-negotiable research constraints

- Use integer micrograms for all gold accounting.
- Never allow total issued supply to exceed eligible reserve.
- A blockchain record is not proof that physical gold exists, is allocated, or is free of liens.
- Do not connect real gold, enable public issuance, or market an investment product during the prototype phase.
- Do not describe the prototype as audited, production-ready, or operationally decentralised.
