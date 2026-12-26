package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/KumulHub/pdg-x/internal/genesis"
)

func main() {
	cfg := genesis.Default()
	if len(os.Args) == 2 {
		data, err := os.ReadFile(os.Args[1])
		if err != nil {
			fail("read genesis: %v", err)
		}
		if err := json.Unmarshal(data, &cfg); err != nil {
			fail("parse genesis: %v", err)
		}
	}

	if err := cfg.Validate(); err != nil {
		fail("genesis rejected: %v", err)
	}

	fmt.Println("PDG-X genesis configuration: VALID")
	fmt.Printf("chain_id: %s\n", cfg.ChainID)
	fmt.Printf("ticker: %s\n", cfg.Ticker)
	fmt.Printf("simulated supply: %d micrograms\n", cfg.InitialSupplyMicrograms)
	fmt.Printf("eligible simulated reserve: %d micrograms\n", cfg.EligibleGoldMicrograms)
	fmt.Printf("issuance_enabled: %t\n", cfg.IssuanceEnabled)
	fmt.Printf("real_gold_connected: %t\n", cfg.RealGoldConnected)
	fmt.Println("NOTE: validation is local software checking; it does not verify physical gold.")
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
