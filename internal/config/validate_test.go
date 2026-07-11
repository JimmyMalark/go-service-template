package config

import "testing"

func TestValidateValidConfig(t *testing.T) {
	cfg := Default()

	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func TestValidateInvalidPort(t *testing.T) {
	cfg := Default()

	cfg.Server.Port = 0

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateInvalidLogLevel(t *testing.T) {
	cfg := Default()

	cfg.Logging.Level = "banana"

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}
