package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

type Config struct {
	SrcDir  string
	OutDir  string
	Formats []string
}

func main() {
	srcDir := flag.String("src", ".", "Source directory containing .go files")
	outDir := flag.String("output", "./docs", "Output directory for generated docs")
	formatStr := flag.String("format", "html,json", "Output formats: html,json")
	flag.Parse()

	config := &Config{
		SrcDir:  *srcDir,
		OutDir:  *outDir,
		Formats: strings.Split(*formatStr, ","),
	}

	if err := run(config); err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func run(config *Config) error {
	if err := os.MkdirAll(config.OutDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	docs, err := parseDirectory(config.SrcDir)
	if err != nil {
		return fmt.Errorf("failed to parse directory: %w", err)
	}

	for _, format := range config.Formats {
		switch strings.TrimSpace(format) {
		case "json":
			if err := generateJSON(docs, config.OutDir); err != nil {
				return fmt.Errorf("failed to generate JSON: %w", err)
			}
		case "html":
			if err := generateHTML(docs, config.OutDir); err != nil {
				return fmt.Errorf("failed to generate HTML: %w", err)
			}
		default:
			log.Printf("Warning: Unknown format '%s', skipping", format)
		}
	}

	fmt.Println("Documentation generated successfully!")
	return nil
}
