// Package config loads the operator-owned configuration for Curator.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Config describes deterministic, configuration-driven curation behavior.
type Config struct {
	Year                int                   `json:"year"`
	Overwrite           bool                  `json:"overwrite"`
	RandomSeed          int64                 `json:"random_seed"`
	Paths               Paths                 `json:"paths"`
	Logging             Logging               `json:"logging"`
	SupportedExtensions []string              `json:"supported_extensions"`
	FallbackCollection  string                `json:"fallback_collection"`
	Collections         map[string]Collection `json:"collections"`
}

// Paths contains filesystem locations, resolved relative to the configuration file.
type Paths struct {
	Source string `json:"source"`
	Output string `json:"output"`
}

// Collection controls classification, selection, location, and deterministic naming.
type Collection struct {
	Aliases     []string `json:"aliases"`
	Destination string   `json:"destination"`
	Prefix      string   `json:"prefix"`
	Limit       int      `json:"limit"`
}

// Logging is reserved for compatible command configuration.
type Logging struct {
	Level  string `json:"level"`
	Format string `json:"format"`
}

// Load reads, validates, and resolves a Curator configuration file.
func Load(path string) (Config, error) {
	if strings.TrimSpace(path) == "" {
		return Config{}, errors.New("config path is required")
	}

	file, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open %q: %w", path, err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	var cfg Config
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode %q: %w", path, err)
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg.resolve(filepath.Dir(path))
}

func (cfg Config) validate() error {
	if cfg.Year < 1900 || cfg.Year > 9999 {
		return fmt.Errorf("year must be a four-digit year, got %d", cfg.Year)
	}
	if cfg.RandomSeed == 0 {
		return errors.New("random_seed must be non-zero")
	}
	if strings.TrimSpace(cfg.Paths.Source) == "" || strings.TrimSpace(cfg.Paths.Output) == "" {
		return errors.New("paths.source and paths.output are required")
	}
	if strings.TrimSpace(cfg.FallbackCollection) == "" {
		return errors.New("fallback_collection is required")
	}
	if len(cfg.Collections) == 0 {
		return errors.New("collections must contain at least one entry")
	}
	if _, ok := cfg.Collections[cfg.FallbackCollection]; !ok {
		return fmt.Errorf("fallback_collection %q has no matching collection", cfg.FallbackCollection)
	}
	for name, collection := range cfg.Collections {
		if strings.TrimSpace(name) == "" {
			return errors.New("collections contains an empty name")
		}
		if collection.Limit < 0 {
			return fmt.Errorf("collections.%s.limit must be non-negative", name)
		}
		if strings.TrimSpace(collection.Destination) == "" {
			return fmt.Errorf("collections.%s.destination is required", name)
		}
		if filepath.IsAbs(collection.Destination) || escapesRoot(collection.Destination) {
			return fmt.Errorf("collections.%s.destination must stay within paths.output", name)
		}
		if strings.TrimSpace(collection.Prefix) == "" {
			return fmt.Errorf("collections.%s.prefix is required", name)
		}
	}
	return nil
}

func (cfg Config) resolve(configDir string) (Config, error) {
	var err error
	if cfg.Paths.Source, err = resolvePath(configDir, cfg.Paths.Source); err != nil {
		return Config{}, fmt.Errorf("resolve paths.source: %w", err)
	}
	if cfg.Paths.Output, err = resolvePath(configDir, cfg.Paths.Output); err != nil {
		return Config{}, fmt.Errorf("resolve paths.output: %w", err)
	}
	cfg.SupportedExtensions = normalizeExtensions(cfg.SupportedExtensions)
	return cfg, nil
}

func resolvePath(base, value string) (string, error) {
	if filepath.IsAbs(value) {
		return filepath.Clean(value), nil
	}
	absBase, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}
	return filepath.Clean(filepath.Join(absBase, value)), nil
}

func escapesRoot(value string) bool {
	clean := filepath.Clean(value)
	return clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator))
}

func normalizeExtensions(extensions []string) []string {
	normalized := make([]string, 0, len(extensions))
	for _, extension := range extensions {
		extension = strings.TrimSpace(strings.ToLower(extension))
		if extension == "" {
			continue
		}
		if !strings.HasPrefix(extension, ".") {
			extension = "." + extension
		}
		normalized = append(normalized, extension)
	}
	slices.Sort(normalized)
	return slices.Compact(normalized)
}
