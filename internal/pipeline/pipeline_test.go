package pipeline

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"atlas-curator/internal/config"
	"atlas-curator/internal/selector"
	"atlas-curator/internal/validator"
)

func TestRunSuccessfulExecution(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	var calls []string
	pipeline := Pipeline{
		cfg: testConfig(),
		out: &output,
		stages: stageRunner{
			loadCSV: recordStage(&calls, "csv", nil),
			scan:    recordStage(&calls, "scan", nil),
			selectFn: func(_ context.Context, state *state) error {
				calls = append(calls, "select")
				state.selectionStats = []selector.SelectionStatistics{
					{Category: "Invoices", Selected: 1},
				}
				return nil
			},
			copy:     recordStage(&calls, "copy", nil),
			rename:   recordStage(&calls, "rename", nil),
			metadata: recordStage(&calls, "metadata", nil),
			manifest: recordStage(&calls, "manifest", nil),
			validate: func(_ context.Context, state *state) error {
				calls = append(calls, "validate")
				state.validationReport = validator.Report{
					Status:          validator.StatusPass,
					PDFsChecked:     1,
					MetadataChecked: 1,
					ManifestRows:    1,
				}
				return nil
			},
		},
	}

	if err := pipeline.Run(context.Background()); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	wantCalls := "csv,scan,select,copy,rename,metadata,manifest,validate"
	if got := strings.Join(calls, ","); got != wantCalls {
		t.Fatalf("calls = %s, want %s", got, wantCalls)
	}
	if !strings.Contains(output.String(), "Pipeline Finished Successfully") {
		t.Fatalf("summary missing success message:\n%s", output.String())
	}
}

func TestRunStopsAfterStageFailure(t *testing.T) {
	t.Parallel()

	var calls []string
	pipeline := Pipeline{
		cfg: testConfig(),
		out: &bytes.Buffer{},
		stages: stageRunner{
			loadCSV: recordStage(&calls, "csv", nil),
			scan:    recordStage(&calls, "scan", errors.New("scan failed")),
			selectFn: func(_ context.Context, _ *state) error {
				calls = append(calls, "select")
				return nil
			},
		},
	}

	if err := pipeline.Run(context.Background()); err == nil {
		t.Fatal("Run succeeded with a failed scan stage")
	}
	if got := strings.Join(calls, ","); got != "csv,scan" {
		t.Fatalf("calls = %s, want csv,scan", got)
	}
}

func TestRunPropagatesStageError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("copy exploded")
	pipeline := Pipeline{
		cfg: testConfig(),
		out: &bytes.Buffer{},
		stages: stageRunner{
			loadCSV:  recordStage(nil, "csv", nil),
			scan:     recordStage(nil, "scan", nil),
			selectFn: recordStage(nil, "select", nil),
			copy:     recordStage(nil, "copy", wantErr),
		},
	}

	err := pipeline.Run(context.Background())
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want wrapping %v", err, wantErr)
	}
}

func TestRunWritesSummary(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	pipeline := Pipeline{
		cfg: testConfig(),
		out: &output,
		stages: stageRunner{
			loadCSV: recordStage(nil, "csv", nil),
			scan:    recordStage(nil, "scan", nil),
			selectFn: func(_ context.Context, state *state) error {
				state.selectionStats = []selector.SelectionStatistics{
					{Category: "InventoryReports", Selected: 20},
					{Category: "Invoices", Selected: 30},
					{Category: "PurchaseOrders", Selected: 25},
					{Category: "ShippingOrders", Selected: 25},
				}
				return nil
			},
			copy:     recordStage(nil, "copy", nil),
			rename:   recordStage(nil, "rename", nil),
			metadata: recordStage(nil, "metadata", nil),
			manifest: recordStage(nil, "manifest", nil),
			validate: func(_ context.Context, state *state) error {
				state.validationReport = validator.Report{
					Status:          validator.StatusPass,
					PDFsChecked:     100,
					MetadataChecked: 100,
					ManifestRows:    100,
				}
				return nil
			},
		},
	}

	if err := pipeline.Run(context.Background()); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	summary := output.String()
	for _, want := range []string{
		"Atlas Curator Pipeline",
		"CSV Loaded",
		"Selection Complete",
		"Validation PASS",
		"Inventory Reports : 20",
		"Total PDFs : 100",
		"Pipeline Finished Successfully",
	} {
		if !strings.Contains(summary, want) {
			t.Fatalf("summary missing %q:\n%s", want, summary)
		}
	}
}

func TestRunValidationFailureSummary(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	pipeline := Pipeline{
		cfg: testConfig(),
		out: &output,
		stages: stageRunner{
			loadCSV:  recordStage(nil, "csv", nil),
			scan:     recordStage(nil, "scan", nil),
			selectFn: recordStage(nil, "select", nil),
			copy:     recordStage(nil, "copy", nil),
			rename:   recordStage(nil, "rename", nil),
			metadata: recordStage(nil, "metadata", nil),
			manifest: recordStage(nil, "manifest", nil),
			validate: func(_ context.Context, state *state) error {
				state.validationReport = validator.Report{Status: validator.StatusFailed}
				return errors.New("validation FAILED")
			},
		},
	}

	if err := pipeline.Run(context.Background()); err == nil {
		t.Fatal("Run succeeded with validation failure")
	}
	summary := output.String()
	if !strings.Contains(summary, "Pipeline FAILED") ||
		!strings.Contains(summary, "Validation FAILED") ||
		!strings.Contains(summary, "validation-report.json") {
		t.Fatalf("failure summary missing expected content:\n%s", summary)
	}
}

func recordStage(calls *[]string, name string, err error) func(context.Context, *state) error {
	return func(context.Context, *state) error {
		if calls != nil {
			*calls = append(*calls, name)
		}
		return err
	}
}

func testConfig() config.Config {
	return config.Config{
		Year: 2026,
		Paths: config.Paths{
			Output: "output",
		},
	}
}
