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

// Config describes all operator-controlled behavior for Atlas Curator.
type Config struct {
	Year                int                 `json:"year"`
	Overwrite           bool                `json:"overwrite"`
	RandomSeed          int64               `json:"random_seed"`
	Paths               Paths               `json:"paths"`
	Logging             Logging             `json:"logging"`
	SupportedExtensions []string            `json:"supported_extensions"`
	CategoryAliases     map[string][]string `json:"category_aliases"`
	CopyLimits          map[string]int      `json:"copy_limits"`
}

// Paths contains repository-relative or absolute filesystem locations.
type Paths struct {
	RepositoryRoot string `json:"repository_root"`
	CoreData       string `json:"core_data"`
	RawDatasets    string `json:"raw_datasets"`
	Output         string `json:"output"`
}

// Logging controls the slog handler used by the command.
type Logging struct {
	Level  string `json:"level"`
	Format string `json:"format"`
}

// Load reads, validates, and resolves a curator configuration file.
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

	resolved, err := cfg.resolve(filepath.Dir(path))
	if err != nil {
		return Config{}, err
	}

	return resolved, nil
}

func (cfg Config) validate() error {
	if cfg.Year < 1900 || cfg.Year > 9999 {
		return fmt.Errorf("year must be a four-digit year, got %d", cfg.Year)
	}
	if cfg.RandomSeed == 0 {
		return errors.New("random_seed must be non-zero")
	}
	if strings.TrimSpace(cfg.Paths.RepositoryRoot) == "" {
		return errors.New("paths.repository_root is required")
	}
	if strings.TrimSpace(cfg.Paths.RawDatasets) == "" {
		return errors.New("paths.raw_datasets is required")
	}
	if strings.TrimSpace(cfg.Paths.CoreData) == "" {
		return errors.New("paths.core_data is required")
	}
	if strings.TrimSpace(cfg.Paths.Output) == "" {
		return errors.New("paths.output is required")
	}
	if len(cfg.SupportedExtensions) == 0 {
		return errors.New("supported_extensions must contain at least one extension")
	}
	if len(cfg.CopyLimits) == 0 {
		return errors.New("copy_limits must contain at least one category")
	}
	if len(cfg.CategoryAliases) == 0 {
		return errors.New("category_aliases must contain at least one category")
	}

	for i, extension := range cfg.SupportedExtensions {
		normalized := normalizeExtension(extension)
		if normalized == "" {
			return fmt.Errorf("supported_extensions[%d] is empty", i)
		}
	}

	for category, limit := range cfg.CopyLimits {
		if strings.TrimSpace(category) == "" {
			return errors.New("copy_limits contains an empty category")
		}
		if limit < 0 {
			return fmt.Errorf("copy_limits.%s must be non-negative", category)
		}
		if _, ok := cfg.CategoryAliases[category]; !ok {
			return fmt.Errorf("copy_limits.%s has no matching category_aliases entry", category)
		}
	}

	return nil
}

func (cfg Config) resolve(configDir string) (Config, error) {
	repositoryRoot, err := resolvePath(configDir, cfg.Paths.RepositoryRoot)
	if err != nil {
		return Config{}, fmt.Errorf("resolve paths.repository_root: %w", err)
	}

	rawDatasets, err := resolvePath(repositoryRoot, cfg.Paths.RawDatasets)
	if err != nil {
		return Config{}, fmt.Errorf("resolve paths.raw_datasets: %w", err)
	}

	coreData, err := resolvePath(repositoryRoot, cfg.Paths.CoreData)
	if err != nil {
		return Config{}, fmt.Errorf("resolve paths.core_data: %w", err)
	}

	output, err := resolvePath(repositoryRoot, cfg.Paths.Output)
	if err != nil {
		return Config{}, fmt.Errorf("resolve paths.output: %w", err)
	}

	cfg.Paths.RepositoryRoot = repositoryRoot
	cfg.Paths.CoreData = coreData
	cfg.Paths.RawDatasets = rawDatasets
	cfg.Paths.Output = output
	cfg.SupportedExtensions = normalizeExtensions(cfg.SupportedExtensions)

	return cfg, nil
}

func resolvePath(base, path string) (string, error) {
	if filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}

	absoluteBase, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}

	return filepath.Clean(filepath.Join(absoluteBase, path)), nil
}

func normalizeExtensions(extensions []string) []string {
	normalized := make([]string, 0, len(extensions))
	for _, extension := range extensions {
		normalized = append(normalized, normalizeExtension(extension))
	}

	slices.Sort(normalized)
	return slices.Compact(normalized)
}

func normalizeExtension(extension string) string {
	extension = strings.TrimSpace(strings.ToLower(extension))
	if extension == "" {
		return ""
	}
	if strings.HasPrefix(extension, ".") {
		return extension
	}
	return "." + extension
}
