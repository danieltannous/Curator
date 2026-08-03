package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadResolvesPathsAndNormalizesExtensions(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	configDir := filepath.Join(root, "tools", "curator", "configs")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatalf("create config dir: %v", err)
	}

	configPath := filepath.Join(configDir, "curator.json")
	configJSON := `{
  "year": 2026,
  "overwrite": false,
  "random_seed": 42,
  "paths": {
    "repository_root": "../../..",
    "core_data": "Core Data",
    "raw_datasets": "Assets/Raw Datasets",
    "output": "tools/curator/output"
  },
  "logging": {
    "level": "info",
    "format": "text"
  },
  "supported_extensions": ["pdf", ".PDF"],
  "category_aliases": {
    "Invoices": ["invoices"]
  },
  "copy_limits": {
    "Invoices": 30
  }
}`
	if err := os.WriteFile(configPath, []byte(configJSON), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.Paths.RepositoryRoot != root {
		t.Fatalf("repository root = %q, want %q", cfg.Paths.RepositoryRoot, root)
	}

	wantRaw := filepath.Join(root, "Assets", "Raw Datasets")
	if cfg.Paths.RawDatasets != wantRaw {
		t.Fatalf("raw datasets = %q, want %q", cfg.Paths.RawDatasets, wantRaw)
	}

	wantCoreData := filepath.Join(root, "Core Data")
	if cfg.Paths.CoreData != wantCoreData {
		t.Fatalf("core data = %q, want %q", cfg.Paths.CoreData, wantCoreData)
	}

	if got := cfg.SupportedExtensions; len(got) != 1 || got[0] != ".pdf" {
		t.Fatalf("supported extensions = %#v, want [.pdf]", got)
	}
}

func TestLoadRejectsUnknownFields(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	configPath := filepath.Join(dir, "curator.json")
	configJSON := `{
  "year": 2026,
  "overwrite": false,
  "random_seed": 42,
  "paths": {
    "repository_root": ".",
    "core_data": "core",
    "raw_datasets": "raw",
    "output": "output"
  },
  "logging": {
    "level": "info",
    "format": "text"
  },
  "supported_extensions": [".pdf"],
  "category_aliases": {
    "Invoices": ["invoices"]
  },
  "copy_limits": {
    "Invoices": 30
  },
  "surprise": true
}`
	if err := os.WriteFile(configPath, []byte(configJSON), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	if _, err := Load(configPath); err == nil {
		t.Fatal("Load succeeded with an unknown field")
	}
}
