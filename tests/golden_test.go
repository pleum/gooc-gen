package tests

import (
	"os"
	"testing"

	"github.com/pleum/gooc-gen/pkg/generator"
	"github.com/pleum/gooc-gen/pkg/parser"
)

// TestGoldenFile compares generated code against golden files.
// Run with UPDATE_GOLDEN=1 to update golden files.
func TestGoldenFile(t *testing.T) {
	data, err := os.ReadFile("../examples/petstore.yaml")
	if err != nil {
		t.Fatalf("Failed to read petstore.yaml: %v", err)
	}

	spec, err := parser.ParseSpec(data)
	if err != nil {
		t.Fatalf("ParseSpec() error = %v", err)
	}

	gen, err := generator.NewGenerator("client")
	if err != nil {
		t.Fatalf("NewGenerator() error = %v", err)
	}

	templateData := generator.TransformSpecWithPackage(spec, "client")
	generated, err := gen.GenerateClient(templateData)
	if err != nil {
		t.Fatalf("GenerateClient() error = %v", err)
	}

	goldenPath := "golden/client.go"

	// Update golden file if requested
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(goldenPath, generated, 0644); err != nil {
			t.Fatalf("Failed to write golden file: %v", err)
		}
		t.Log("Updated golden file")
		return
	}

	// Read golden file
	golden, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("Failed to read golden file %s: %v\nRun with UPDATE_GOLDEN=1 to create it.", goldenPath, err)
	}

	// Compare
	if string(generated) != string(golden) {
		// Find first difference
		for i := 0; i < len(generated) && i < len(golden); i++ {
			if generated[i] != golden[i] {
				t.Errorf("Generated code differs from golden at byte %d:\ngot:      %q\ngolden:   %q",
					i, generated[i:min(i+50, len(generated))], golden[i:min(i+50, len(golden))])
				break
			}
		}
		if len(generated) != len(golden) {
			t.Errorf("Generated code length (%d) differs from golden (%d)", len(generated), len(golden))
		}
		t.Errorf("Generated code does not match golden file.\nRun with UPDATE_GOLDEN=1 to update.")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
