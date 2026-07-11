package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSave(t *testing.T) {
	cfg := Default()

	path := filepath.Join(t.TempDir(), "config.yaml")

	if err := Save(path, cfg, false); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestSaveWithForce(t *testing.T) {
	cfg := Default()

	path := filepath.Join(t.TempDir(), "config.yaml")

	if err := Save(path, cfg, false); err != nil {
		t.Fatal(err)
	}

	if err := Save(path, cfg, true); err != nil {
		t.Fatal(err)
	}
}
