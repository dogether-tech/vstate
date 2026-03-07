package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfigIsValid(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Default config should be valid: %v", err)
	}
}

func TestValidateRejectsEmptyProvider(t *testing.T) {
	cfg := Default()
	cfg.Runtime.Provider = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for empty provider")
	}
}

func TestValidateRejectsEmptyModel(t *testing.T) {
	cfg := Default()
	cfg.Runtime.Model = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for empty model")
	}
}

func TestValidateRejectsInvalidBackend(t *testing.T) {
	cfg := Default()
	cfg.Storage.Backend = "gcs"
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error for invalid backend")
	}
}

func TestSaveAndLoad(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, FileName)

	cfg := Default()
	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.Version != cfg.Version {
		t.Errorf("version mismatch: got %d, want %d", loaded.Version, cfg.Version)
	}
	if loaded.Runtime.Provider != cfg.Runtime.Provider {
		t.Errorf("provider mismatch: got %q, want %q", loaded.Runtime.Provider, cfg.Runtime.Provider)
	}
	if loaded.Runtime.Model != cfg.Runtime.Model {
		t.Errorf("model mismatch: got %q, want %q", loaded.Runtime.Model, cfg.Runtime.Model)
	}
	if loaded.Storage.Backend != cfg.Storage.Backend {
		t.Errorf("backend mismatch: got %q, want %q", loaded.Storage.Backend, cfg.Storage.Backend)
	}
}

func TestLoadMissingFileReturnsError(t *testing.T) {
	_, err := Load("/nonexistent/vstate.yaml")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestSaveCreatesFile(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, FileName)

	cfg := Default()
	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("file not created: %v", err)
	}
}
