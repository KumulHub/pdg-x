package genesis

import "testing"

func TestDefaultConfigIsValid(t *testing.T) {
	if err := Default().Validate(); err != nil {
		t.Fatalf("default config should be valid: %v", err)
	}
}

func TestRejectsSupplyAboveReserve(t *testing.T) {
	cfg := Default()
	cfg.InitialSupplyMicrograms++
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected supply-above-reserve configuration to be rejected")
	}
}

func TestRejectsIssuanceEnabled(t *testing.T) {
	cfg := Default()
	cfg.IssuanceEnabled = true
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected issuance-enabled configuration to be rejected")
	}
}

func TestRejectsRealGoldConnection(t *testing.T) {
	cfg := Default()
	cfg.RealGoldConnected = true
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected real-gold connection to be rejected")
	}
}

func TestRejectsWrongChainID(t *testing.T) {
	cfg := Default()
	cfg.ChainID = "another-chain"
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected wrong chain ID to be rejected")
	}
}
