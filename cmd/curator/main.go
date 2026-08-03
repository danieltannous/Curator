package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/danieltannous/curator/internal/config"
	"github.com/danieltannous/curator/internal/pipeline"
	"github.com/danieltannous/curator/internal/version"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "curator: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if wantsHelp(args) {
		printHelp(os.Stdout)
		return nil
	}

	flags := flag.NewFlagSet("curator", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)

	configPath := flags.String("config", defaultConfigPath(), "path to curator configuration")
	if err := flags.Parse(args); err != nil {
		return err
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	return pipeline.New(cfg, os.Stdout).Run(ctx)
}

func wantsHelp(args []string) bool {
	for _, arg := range args {
		switch arg {
		case "-h", "--help", "-help":
			return true
		}
	}
	return false
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, "Curator %s\n\n", version.Version)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  curator [-config path]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Example:")
	fmt.Fprintln(w, "  go run ./cmd/curator -config configs/curator.json")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Pipeline:")
	fmt.Fprintln(w, "  Scan -> Select -> Copy -> Rename -> Metadata -> Manifest -> Validate -> Summary")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Curator builds a deterministic curated file dataset, writes metadata and a manifest,")
	fmt.Fprintln(w, "then validates the complete output before reporting success.")
}

func defaultConfigPath() string {
	return filepath.Join("configs", "curator.json")
}
