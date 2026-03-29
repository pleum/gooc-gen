package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/pleum/gooc-gen/pkg/generator"
	"github.com/pleum/gooc-gen/pkg/parser"
	"github.com/urfave/cli/v3"
)

// Version is set at build time via ldflags
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	cmd := &cli.Command{
		Name:        "gooc-gen",
		Usage:       "OpenCollection YAML parser and Go HTTP client generator",
		UsageText:   "gooc-gen [global options] command [command options]",
		Version:     fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, date),
		Description: "Generate Go HTTP clients from OpenCollection YAML API specifications",
		Commands: []*cli.Command{
			{
				Name:      "parse",
				Usage:     "Parse and validate an OpenCollection spec file",
				UsageText: "gooc-gen parse --file SPEC_FILE",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "file",
						Aliases:  []string{"f"},
						Usage:    "Path to OpenCollection YAML spec file",
						Required: true,
					},
					&cli.BoolFlag{
						Name:    "json",
						Aliases: []string{"j"},
						Usage:   "Output parsed spec as JSON",
					},
				},
				Action: parseAction,
			},
			{
				Name:      "generate",
				Usage:     "Generate Go HTTP client from spec file",
				UsageText: "gooc-gen generate --file SPEC_FILE --output OUTPUT_DIR",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "file",
						Aliases:  []string{"f"},
						Usage:    "Path to OpenCollection YAML spec file",
						Required: true,
					},
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "Output directory for generated code",
						Value:   "./generated",
					},
					&cli.StringFlag{
						Name:    "package",
						Aliases: []string{"p"},
						Usage:   "Package name for generated code",
						Value:   "client",
					},
				},
				Action: generateAction,
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func parseAction(ctx context.Context, cmd *cli.Command) error {
	filePath := cmd.String("file")
	outputJSON := cmd.Bool("json")

	// Read and parse the spec file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", filePath, err)
	}

	spec, err := parser.ParseSpec(data)
	if err != nil {
		return fmt.Errorf("failed to parse spec: %w", err)
	}

	if outputJSON {
		// Output as JSON
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(spec); err != nil {
			return fmt.Errorf("failed to encode JSON: %w", err)
		}
	} else {
		// Output summary
		fmt.Printf("✓ Successfully parsed: %s\n\n", filePath)
		fmt.Printf("Collection: %s\n", spec.Collection.Name)
		if spec.Collection.Description != "" {
			fmt.Printf("Description: %s\n", spec.Collection.Description)
		}
		if spec.Collection.Version != "" {
			fmt.Printf("Version: %s\n", spec.Collection.Version)
		}
		if len(spec.Collection.Authors) > 0 {
			fmt.Printf("Authors:\n")
			for _, author := range spec.Collection.Authors {
				fmt.Printf("  - %s", author.Name)
				if author.Email != "" {
					fmt.Printf(" <%s>", author.Email)
				}
				fmt.Println()
			}
		}
		fmt.Printf("\nRequests: %d\n", len(spec.Requests))
		for _, req := range spec.Requests {
			fmt.Printf("  - [%s] %s: %s\n", req.Method, req.ID, req.Name)
		}
		if len(spec.Environments) > 0 {
			fmt.Printf("\nEnvironments: %d\n", len(spec.Environments))
			for _, env := range spec.Environments {
				fmt.Printf("  - %s (%d variables)\n", env.Name, len(env.Variables))
			}
		}
	}

	return nil
}

func generateAction(ctx context.Context, cmd *cli.Command) error {
	filePath := cmd.String("file")
	outputDir := cmd.String("output")
	packageName := cmd.String("package")

	// Read and parse the spec file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", filePath, err)
	}

	spec, err := parser.ParseSpec(data)
	if err != nil {
		return fmt.Errorf("failed to parse spec: %w", err)
	}

	// Create generator
	gen, err := generator.NewGenerator(packageName)
	if err != nil {
		return fmt.Errorf("failed to create generator: %w", err)
	}

	// Transform spec to template data
	templateData := generator.TransformSpecWithPackage(spec, packageName)

	// Generate client code
	code, err := gen.GenerateClient(templateData)
	if err != nil {
		return fmt.Errorf("failed to generate code: %w", err)
	}

	// Generate types if any
	typesCode, err := gen.GenerateTypes(templateData)
	if err != nil {
		return fmt.Errorf("failed to generate types: %w", err)
	}

	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Write generated client file
	outputFile := outputDir + "/client.go"
	if err := os.WriteFile(outputFile, code, 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	// Write types file if generated
	if typesCode != nil {
		typesFile := outputDir + "/types.go"
		if err := os.WriteFile(typesFile, typesCode, 0644); err != nil {
			return fmt.Errorf("failed to write types file: %w", err)
		}
		fmt.Printf("✓ Generated types: %s\n", typesFile)
	}

	fmt.Printf("✓ Generated client for: %s\n", spec.Collection.Name)
	fmt.Printf("✓ Output: %s\n", outputFile)
	fmt.Printf("✓ Package: %s\n", packageName)

	return nil
}
