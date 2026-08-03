// Package pipeline orchestrates Curator's deterministic file-processing stages.
package pipeline

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"slices"

	"github.com/danieltannous/curator/internal/config"
	"github.com/danieltannous/curator/internal/copier"
	"github.com/danieltannous/curator/internal/manifest"
	"github.com/danieltannous/curator/internal/metadata"
	"github.com/danieltannous/curator/internal/renamer"
	"github.com/danieltannous/curator/internal/scanner"
	"github.com/danieltannous/curator/internal/selector"
	"github.com/danieltannous/curator/internal/validator"
	"github.com/danieltannous/curator/internal/version"
)

// Pipeline executes configured curation stages in order.
type Pipeline struct {
	cfg    config.Config
	out    io.Writer
	stages stageRunner
}
type stageRunner struct {
	scan, selectFn, copy, rename, metadata, manifest, validate func(context.Context, *state) error
}
type state struct {
	cfg                 config.Config
	documents, selected []scanner.RawDocument
	selectionStats      []selector.SelectionStatistics
	validationReport    validator.Report
}

func New(cfg config.Config, out io.Writer) Pipeline {
	return Pipeline{cfg: cfg, out: out, stages: defaultStages()}
}

func (pipeline Pipeline) Run(ctx context.Context) error {
	if pipeline.out == nil {
		pipeline.out = io.Discard
	}
	runState := &state{cfg: pipeline.cfg}
	stages := pipeline.stages.withDefaults()
	for _, stage := range []struct {
		name string
		run  func(context.Context, *state) error
	}{
		{"Scanner", stages.scan}, {"Selection", stages.selectFn}, {"Copy", stages.copy}, {"Rename", stages.rename}, {"Metadata", stages.metadata}, {"Manifest", stages.manifest}, {"Validation", stages.validate},
	} {
		if err := stage.run(ctx, runState); err != nil {
			writeFailure(pipeline.out, stage.name, runState)
			return fmt.Errorf("%s stage failed: %w", stage.name, err)
		}
	}
	writeSuccessSummary(pipeline.out, runState)
	return nil
}

func defaultStages() stageRunner {
	return stageRunner{
		scan: func(ctx context.Context, state *state) error {
			documents, err := scanner.Scan(ctx, scanner.Options{Root: state.cfg.Paths.Source, SupportedExtensions: state.cfg.SupportedExtensions, CategoryAliases: aliases(state.cfg.Collections), FallbackCategory: state.cfg.FallbackCollection})
			state.documents = documents
			return err
		},
		selectFn: func(_ context.Context, state *state) error {
			selected, stats, err := selector.SelectByCategory(state.documents, limits(state.cfg.Collections), selector.AlphabeticalStrategy{})
			state.selected, state.selectionStats = selected, stats
			return err
		},
		copy: func(_ context.Context, state *state) error {
			rules := rules(state.cfg.Collections)
			pending, err := renamer.DocumentsNeedingCopy(state.selected, renamer.Options{OutputRoot: state.cfg.Paths.Output, Year: state.cfg.Year, Rules: rules})
			if err != nil {
				return err
			}
			_, _, err = copier.CopyDocuments(pending, copier.Options{OutputRoot: state.cfg.Paths.Output, DestinationDirectories: destinations(state.cfg.Collections), Overwrite: state.cfg.Overwrite})
			return err
		},
		rename: func(_ context.Context, state *state) error {
			_, _, err := renamer.RenameDocuments(state.selected, renamer.Options{OutputRoot: state.cfg.Paths.Output, Year: state.cfg.Year, Rules: rules(state.cfg.Collections)})
			return err
		},
		metadata: func(_ context.Context, state *state) error {
			planned, err := renamer.PlanDocuments(state.selected, renamer.Options{OutputRoot: state.cfg.Paths.Output, Year: state.cfg.Year, Rules: rules(state.cfg.Collections)})
			if err != nil {
				return err
			}
			_, _, err = metadata.Generate(planned)
			return err
		},
		manifest: func(_ context.Context, state *state) error {
			_, err := manifest.Build(manifest.Options{MetadataRoots: []string{state.cfg.Paths.Output}, OutputPath: filepath.Join(state.cfg.Paths.Output, "manifest.csv")})
			return err
		},
		validate: func(_ context.Context, state *state) error {
			report, err := validator.Validate(validator.Options{ManifestPath: filepath.Join(state.cfg.Paths.Output, "manifest.csv"), DatasetRoots: []string{state.cfg.Paths.Output}, ReportPath: filepath.Join(state.cfg.Paths.Output, "validation-report.json")})
			state.validationReport = report
			if err != nil {
				return err
			}
			if report.Status == validator.StatusFailed {
				return fmt.Errorf("validation FAILED; see %s", filepath.Join(state.cfg.Paths.Output, "validation-report.json"))
			}
			return nil
		},
	}
}

func (runner stageRunner) withDefaults() stageRunner {
	defaults := defaultStages()
	if runner.scan == nil {
		runner.scan = defaults.scan
	}
	if runner.selectFn == nil {
		runner.selectFn = defaults.selectFn
	}
	if runner.copy == nil {
		runner.copy = defaults.copy
	}
	if runner.rename == nil {
		runner.rename = defaults.rename
	}
	if runner.metadata == nil {
		runner.metadata = defaults.metadata
	}
	if runner.manifest == nil {
		runner.manifest = defaults.manifest
	}
	if runner.validate == nil {
		runner.validate = defaults.validate
	}
	return runner
}
func aliases(collections map[string]config.Collection) map[string][]string {
	result := make(map[string][]string, len(collections))
	for name, collection := range collections {
		result[name] = collection.Aliases
	}
	return result
}
func limits(collections map[string]config.Collection) map[string]int {
	result := make(map[string]int, len(collections))
	for name, collection := range collections {
		result[name] = collection.Limit
	}
	return result
}
func destinations(collections map[string]config.Collection) map[string]string {
	result := make(map[string]string, len(collections))
	for name, collection := range collections {
		result[name] = collection.Destination
	}
	return result
}
func rules(collections map[string]config.Collection) map[string]renamer.Rule {
	result := make(map[string]renamer.Rule, len(collections))
	for name, collection := range collections {
		result[name] = renamer.Rule{Destination: collection.Destination, Prefix: collection.Prefix}
	}
	return result
}

func writeFailure(out io.Writer, failedStage string, state *state) {
	fmt.Fprintln(out, "\n========================================\nPipeline FAILED\n========================================")
	if failedStage == "Validation" {
		fmt.Fprintf(out, "\nValidation FAILED\n\nSee:\n%s\n", filepath.Join(state.cfg.Paths.Output, "validation-report.json"))
	}
	fmt.Fprintln(out, "========================================")
}
func writeSuccessSummary(out io.Writer, state *state) {
	fmt.Fprintf(out, "\n========================================\nCurator Pipeline %s\n========================================\n\n", version.Version)
	fmt.Fprintln(out, "Scan Complete\nSelection Complete\nCopy Complete\nRename Complete\nMetadata Complete\nManifest Complete")
	fmt.Fprintf(out, "Validation %s\n\n----------------------------------------\nDataset Summary\n\n", state.validationReport.Status)
	for _, stat := range state.selectionStats {
		fmt.Fprintf(out, "%s : %d\n", stat.Category, stat.Selected)
	}
	fmt.Fprintf(out, "\n----------------------------------------\n\nTotal Files : %d\nMetadata Files : %d\nManifest Rows : %d\nValidation : %s\n\n========================================\nPipeline Finished Successfully\n========================================\n", state.validationReport.FilesChecked, state.validationReport.MetadataChecked, state.validationReport.ManifestRows, state.validationReport.Status)
}
func selectionCounts(stats []selector.SelectionStatistics) map[string]int {
	counts := make(map[string]int, len(stats))
	for _, stat := range stats {
		counts[stat.Category] = stat.Selected
	}
	return counts
}
func sortedCollectionNames(collections map[string]config.Collection) []string {
	names := make([]string, 0, len(collections))
	for name := range collections {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}
