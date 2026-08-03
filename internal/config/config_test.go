package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadResolvesGenericConfiguration(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	configDir := filepath.Join(root, "configs")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(configDir, "curator.json")
	content := `{"year":2026,"random_seed":1,"paths":{"source":"../input","output":"../output"},"fallback_collection":"General","supported_extensions":[],"collections":{"General":{"destination":"files","prefix":"FILE","limit":0}}}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Paths.Source != filepath.Join(root, "input") || cfg.Paths.Output != filepath.Join(root, "output") {
		t.Fatalf("paths not resolved: %#v", cfg.Paths)
	}
	if len(cfg.SupportedExtensions) != 0 {
		t.Fatalf("empty extension filter should accept all files")
	}
}

func TestLoadRejectsInvalidCollectionDestination(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "curator.json")
	content := `{"year":2026,"random_seed":1,"paths":{"source":"input","output":"output"},"fallback_collection":"General","collections":{"General":{"destination":"../outside","prefix":"FILE","limit":1}}}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("Load succeeded with an escaping destination")
	}
}
