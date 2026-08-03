package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/danieltannous/curator/internal/browserauth"
	"github.com/danieltannous/curator/internal/databankimporter"
)

func main() {
	flags := flag.NewFlagSet("databank-importer", flag.ExitOnError)
	manifestPath := flags.String("manifest", "output/manifest.csv", "path to Curator manifest.csv")
	validationPath := flags.String("validation-report", "output/validation-report.json", "path to Curator validation report")
	baseURL := flags.String("url", getenv("DATABANK_URL", "http://localhost:8080"), "Data-Bank API URL")
	privacy := flags.String("privacy", getenv("DATABANK_PRIVACY", databankimporter.PrivacyEveryone), "Data-Bank privacy: everyone or private")
	browserAuth := flags.Bool("browser-auth", false, "receive a one-time token from the signed-in Data-Bank browser")
	flags.Parse(os.Args[1:])
	token := os.Getenv("DATABANK_TOKEN")
	if *browserAuth {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		var err error
		token, err = browserauth.Receive(ctx, getenv("DATABANK_BROWSER_ORIGIN", "http://localhost:3000"), os.Stdout)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Data-Bank browser authentication failed: %v\n", err)
			os.Exit(1)
		}
	}

	stats, err := databankimporter.Import(context.Background(), databankimporter.Options{
		ManifestPath:         *manifestPath,
		ValidationReportPath: *validationPath,
		BaseURL:              *baseURL,
		Token:                token,
		Privacy:              *privacy,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Data-Bank import failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Data-Bank Import Complete")
	fmt.Printf("Folders Created: %d\n", stats.FoldersCreated)
	fmt.Printf("Uploaded: %d\n", stats.Uploaded)
	fmt.Printf("Skipped Existing: %d\n", stats.SkippedExisting)
	fmt.Printf("Metadata Updated: %d\n", stats.MetadataUpdated)
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
