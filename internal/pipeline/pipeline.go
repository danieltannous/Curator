package pipeline

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"atlas-curator/internal/config"
	"atlas-curator/internal/copier"
	"atlas-curator/internal/csvloader"
	"atlas-curator/internal/manifest"
	"atlas-curator/internal/metadata"
	"atlas-curator/internal/renamer"
	"atlas-curator/internal/scanner"
	"atlas-curator/internal/selector"
	"atlas-curator/internal/validator"
	"atlas-curator/internal/version"
)

// Pipeline executes the Atlas Curator stages in order.
type Pipeline struct {
	cfg    config.Config
	out    io.Writer
	stages stageRunner
}

type stageRunner struct {
	loadCSV  func(context.Context, *state) error
	scan     func(context.Context, *state) error
	selectFn func(context.Context, *state) error
	copy     func(context.Context, *state) error
	rename   func(context.Context, *state) error
	metadata func(context.Context, *state) error
	manifest func(context.Context, *state) error
	validate func(context.Context, *state) error
}

type state struct {
	cfg              config.Config
	documents        []scanner.RawDocument
	selected         []scanner.RawDocument
	planned          []renamer.PlannedDocument
	selectionStats   []selector.SelectionStatistics
	metadataStats    metadata.Statistics
	manifestStats    manifest.Statistics
	validationReport validator.Report
}

// New creates a production pipeline using the existing processing packages.
func New(cfg config.Config, out io.Writer) Pipeline {
	return Pipeline{
		cfg:    cfg,
		out:    out,
		stages: defaultStages(),
	}
}

// Run executes every pipeline stage, stopping at the first unrecoverable error.
func (pipeline Pipeline) Run(ctx context.Context) error {
	if pipeline.out == nil {
		pipeline.out = io.Discard
	}

	stages := pipeline.stages.withDefaults()
	runState := &state{cfg: pipeline.cfg}

	orderedStages := []struct {
		name string
		run  func(context.Context, *state) error
	}{
		{name: "CSV Loader", run: stages.loadCSV},
		{name: "Scanner", run: stages.scan},
		{name: "Selection", run: stages.selectFn},
		{name: "Copy", run: stages.copy},
		{name: "Rename", run: stages.rename},
		{name: "Metadata", run: stages.metadata},
		{name: "Manifest", run: stages.manifest},
		{name: "Validation", run: stages.validate},
	}

	for _, stage := range orderedStages {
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
		loadCSV: func(_ context.Context, state *state) error {
			_, err := csvloader.LoadAll(state.cfg.Paths.CoreData)
			return err
		},
		scan: func(ctx context.Context, state *state) error {
			documents, err := scanner.Scan(ctx, scanner.Options{
				Root:                state.cfg.Paths.RawDatasets,
				SupportedExtensions: state.cfg.SupportedExtensions,
				CategoryAliases:     state.cfg.CategoryAliases,
			})
			if err != nil {
				return err
			}
			state.documents = documents
			return nil
		},
		selectFn: func(_ context.Context, state *state) error {
			selected, stats, err := selector.SelectByCategory(state.documents, state.cfg.CopyLimits, selector.AlphabeticalStrategy{})
			if err != nil {
				return err
			}
			state.selected = selected
			state.selectionStats = stats
			return nil
		},
		copy: func(_ context.Context, state *state) error {
			copyCandidates, err := renamer.DocumentsNeedingCopy(state.selected, renamer.Options{
				RepositoryRoot: state.cfg.Paths.RepositoryRoot,
				Year:           state.cfg.Year,
			})
			if err != nil {
				return err
			}

			_, _, err = copier.CopyDocuments(copyCandidates, copier.Options{
				RepositoryRoot: state.cfg.Paths.RepositoryRoot,
				Overwrite:      state.cfg.Overwrite,
			})
			return err
		},
		rename: func(_ context.Context, state *state) error {
			_, _, err := renamer.RenameDocuments(state.selected, renamer.Options{
				RepositoryRoot: state.cfg.Paths.RepositoryRoot,
				Year:           state.cfg.Year,
			})
			return err
		},
		metadata: func(_ context.Context, state *state) error {
			planned, err := renamer.PlanDocuments(state.selected, renamer.Options{
				RepositoryRoot: state.cfg.Paths.RepositoryRoot,
				Year:           state.cfg.Year,
			})
			if err != nil {
				return err
			}
			state.planned = planned

			_, stats, err := metadata.Generate(planned)
			if err != nil {
				return err
			}
			state.metadataStats = stats
			return nil
		},
		manifest: func(_ context.Context, state *state) error {
			stats, err := manifest.Build(manifest.Options{
				MetadataRoots: manifest.AtlasMetadataRoots(state.cfg.Paths.RepositoryRoot),
				OutputPath:    filepath.Join(state.cfg.Paths.Output, "manifest.csv"),
			})
			if err != nil {
				return err
			}
			state.manifestStats = stats
			return nil
		},
		validate: func(_ context.Context, state *state) error {
			report, err := validator.Validate(validator.Options{
				ManifestPath: filepath.Join(state.cfg.Paths.Output, "manifest.csv"),
				DatasetRoots: manifest.AtlasMetadataRoots(state.cfg.Paths.RepositoryRoot),
				ReportPath:   filepath.Join(state.cfg.Paths.Output, "validation-report.json"),
			})
			if err != nil {
				return err
			}
			state.validationReport = report
			if report.Status == validator.StatusFailed {
				return fmt.Errorf("validation FAILED; see %s", filepath.Join(state.cfg.Paths.Output, "validation-report.json"))
			}
			return nil
		},
	}
}

func (runner stageRunner) withDefaults() stageRunner {
	defaults := defaultStages()
	if runner.loadCSV == nil {
		runner.loadCSV = defaults.loadCSV
	}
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

func writeFailure(out io.Writer, failedStage string, state *state) {
	fmt.Fprintln(out)
	fmt.Fprintln(out, "========================================")
	fmt.Fprintln(out, "Pipeline FAILED")
	fmt.Fprintln(out, "========================================")
	if failedStage == "Validation" {
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Validation FAILED")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "See:")
		fmt.Fprintln(out, filepath.Join(state.cfg.Paths.Output, "validation-report.json"))
	}
	fmt.Fprintln(out, "========================================")
}

func writeSuccessSummary(out io.Writer, state *state) {
	counts := selectionCounts(state.selectionStats)

	fmt.Fprintln(out)
	fmt.Fprintln(out, "========================================")
	fmt.Fprintf(out, "Atlas Curator Pipeline %s\n", version.Version)
	fmt.Fprintln(out, "========================================")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "CSV Loaded")
	fmt.Fprintln(out, "Selection Complete")
	fmt.Fprintln(out, "Copy Complete")
	fmt.Fprintln(out, "Rename Complete")
	fmt.Fprintln(out, "Metadata Complete")
	fmt.Fprintln(out, "Manifest Complete")
	fmt.Fprintf(out, "Validation %s\n", state.validationReport.Status)
	fmt.Fprintln(out)
	fmt.Fprintln(out, "----------------------------------------")
	fmt.Fprintln(out, "Dataset Summary")
	fmt.Fprintln(out)
	fmt.Fprintf(out, "Inventory Reports : %d\n", counts["InventoryReports"])
	fmt.Fprintf(out, "Invoices : %d\n", counts["Invoices"])
	fmt.Fprintf(out, "Purchase Orders : %d\n", counts["PurchaseOrders"])
	fmt.Fprintf(out, "Shipping Orders : %d\n", counts["ShippingOrders"])
	fmt.Fprintln(out)
	fmt.Fprintln(out, "----------------------------------------")
	fmt.Fprintln(out)
	fmt.Fprintf(out, "Total PDFs : %d\n", state.validationReport.PDFsChecked)
	fmt.Fprintf(out, "Metadata Files : %d\n", state.validationReport.MetadataChecked)
	fmt.Fprintf(out, "Manifest Rows : %d\n", state.validationReport.ManifestRows)
	fmt.Fprintf(out, "Validation : %s\n", state.validationReport.Status)
	fmt.Fprintln(out)
	fmt.Fprintln(out, "========================================")
	fmt.Fprintln(out, "Pipeline Finished Successfully")
	fmt.Fprintln(out, "========================================")
}

func selectionCounts(stats []selector.SelectionStatistics) map[string]int {
	counts := make(map[string]int, len(stats))
	for _, stat := range stats {
		counts[stat.Category] = stat.Selected
	}
	return counts
}
