// Package genesis validates the initial research-network configuration.
package genesis

import (
	"errors"
	"fmt"
)

const (
	ChainID            = "pdgx-testnet-1"
	Ticker             = "PDG"
	InitialSupply      = uint64(10_000_000_000) // micrograms: simulated 10,000 grams
	MicrogramsPerGram  = uint64(1_000_000)
)

type Config struct {
	ChainID                  string `json:"chain_id"`
	TokenName                string `json:"token_name"`
	Ticker                   string `json:"ticker"`
	GramsPerPDG              uint64 `json:"grams_per_pdg"`
	InitialSupplyMicrograms  uint64 `json:"initial_supply_micrograms"`
	EligibleGoldMicrograms   uint64 `json:"eligible_gold_micrograms"`
	IssuanceEnabled          bool   `json:"issuance_enabled"`
	RealGoldConnected        bool   `json:"real_gold_connected"`
}

// Default returns a safe, simulated-only genesis configuration.
func Default() Config {
	return Config{
		ChainID:                 ChainID,
		TokenName:               "Programmable Digital Gold",
		Ticker:                  Ticker,
		GramsPerPDG:             1,
		InitialSupplyMicrograms: InitialSupply,
		EligibleGoldMicrograms:  InitialSupply,
		IssuanceEnabled:         false,
		RealGoldConnected:       false,
	}
}

// Validate checks protocol constants and conservative research-phase limits.
// It cannot attest to the existence, ownership, quality, or legal status of gold.
func (c Config) Validate() error {
	if c.ChainID != ChainID {
		return fmt.Errorf("chain_id must be %q", ChainID)
	}
	if c.TokenName == "" {
		return errors.New("token_name must not be empty")
	}
	if c.Ticker != Ticker {
		return fmt.Errorf("ticker must be %q", Ticker)
	}
	if c.GramsPerPDG != 1 {
		return errors.New("grams_per_pdg must be 1 in this research specification")
	}
	if c.InitialSupplyMicrograms > c.EligibleGoldMicrograms {
		return errors.New("initial supply exceeds eligible simulated gold reserve")
	}
	if c.IssuanceEnabled {
		return errors.New("issuance must remain disabled in the initial research phase")
	}
	if c.RealGoldConnected {
		return errors.New("real-gold integrations are prohibited in the simulation phase")
	}
	return nil
}
