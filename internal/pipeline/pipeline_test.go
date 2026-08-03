package pipeline

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/danieltannous/curator/internal/config"
)

func TestPipelineCuratesArbitraryFile(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "photo.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	pipeline := New(testConfig(source, filepath.Join(root, "output")), &output)
	if err := pipeline.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "Total Files : 1") {
		t.Fatalf("summary=%s", output.String())
	}
	if _, err := os.Stat(filepath.Join(root, "output", "files", "FILE-2026-001.png.metadata.json")); err != nil {
		t.Fatal(err)
	}
}

func TestPipelineStopsAfterFailedStage(t *testing.T) {
	called := false
	pipeline := Pipeline{cfg: testConfig(t.TempDir(), t.TempDir()), stages: stageRunner{scan: func(context.Context, *state) error { return errors.New("scan failed") }, selectFn: func(context.Context, *state) error { called = true; return nil }}}
	if err := pipeline.Run(context.Background()); err == nil {
		t.Fatal("Run succeeded")
	}
	if called {
		t.Fatal("later stage ran")
	}
}

func testConfig(source, output string) config.Config {
	return config.Config{Year: 2026, RandomSeed: 1, Paths: config.Paths{Source: source, Output: output}, FallbackCollection: "General", Collections: map[string]config.Collection{"General": {Destination: "files", Prefix: "FILE", Limit: 0}}}
}
