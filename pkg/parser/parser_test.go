package parser

import (
	"os"
	"strings"
	"testing"

	"github.com/pleum/gooc-gen/pkg/models"
)

func TestParseSpec(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
		check   func(t *testing.T, spec *models.Spec)
	}{
		{
			name: "valid minimal spec",
			input: `
version: "1.0"
collection:
  name: Test API
requests: []
`,
			wantErr: false,
			check: func(t *testing.T, spec *models.Spec) {
				if spec.Version != "1.0" {
					t.Errorf("Version = %q, want %q", spec.Version, "1.0")
				}
				if spec.Collection.Name != "Test API" {
					t.Errorf("Collection.Name = %q, want %q", spec.Collection.Name, "Test API")
				}
			},
		},
		{
			name: "valid spec with requests",
			input: `
version: "1.0"
collection:
  name: Pet API
  description: A pet store API
  version: "1.0.0"
  authors:
    - name: John Doe
      email: john@example.com
requests:
  - id: get-pet
    name: Get Pet
    method: GET
    url: http://example.com/pets/1
    headers:
      - name: Accept
        value: application/json
`,
			wantErr: false,
			check: func(t *testing.T, spec *models.Spec) {
				if len(spec.Requests) != 1 {
					t.Fatalf("Requests count = %d, want 1", len(spec.Requests))
				}
				req := spec.Requests[0]
				if req.ID != "get-pet" {
					t.Errorf("Request.ID = %q, want %q", req.ID, "get-pet")
				}
				if req.Method != "GET" {
					t.Errorf("Request.Method = %q, want %q", req.Method, "GET")
				}
			},
		},
		{
			name:    "missing collection name",
			input:   `version: "1.0"\ncollection: {}`,
			wantErr: true,
		},
		{
			name: "missing request id",
			input: `
version: "1.0"
collection:
  name: Test
requests:
  - name: Test Request
    method: GET
    url: http://example.com
`,
			wantErr: true,
		},
		{
			name: "missing request method",
			input: `
version: "1.0"
collection:
  name: Test
requests:
  - id: test
    name: Test
    url: http://example.com
`,
			wantErr: true,
		},
		{
			name: "missing request url",
			input: `
version: "1.0"
collection:
  name: Test
requests:
  - id: test
    name: Test
    method: GET
`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec, err := ParseSpec([]byte(tt.input))
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseSpec() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err == nil && tt.check != nil {
				tt.check(t, spec)
			}
		})
	}
}

func TestParseSpecFromReader(t *testing.T) {
	input := `
version: "1.0"
collection:
  name: Reader Test
requests: []
`
	reader := strings.NewReader(input)
	spec, err := ParseSpecFromReader(reader)
	if err != nil {
		t.Fatalf("ParseSpecFromReader() error = %v", err)
	}
	if spec.Collection.Name != "Reader Test" {
		t.Errorf("Collection.Name = %q, want %q", spec.Collection.Name, "Reader Test")
	}
}

func TestParsePetStoreExample(t *testing.T) {
	data, err := os.ReadFile("../../examples/petstore.yaml")
	if err != nil {
		t.Fatalf("Failed to read petstore.yaml: %v", err)
	}

	spec, err := ParseSpec(data)
	if err != nil {
		t.Fatalf("ParseSpec() error = %v", err)
	}

	// Check collection
	if spec.Collection.Name != "Pet Store API" {
		t.Errorf("Collection.Name = %q, want %q", spec.Collection.Name, "Pet Store API")
	}

	// Check requests
	if len(spec.Requests) != 7 {
		t.Errorf("Requests count = %d, want 7", len(spec.Requests))
	}

	// Check first request
	if len(spec.Requests) > 0 {
		req := spec.Requests[0]
		if req.ID != "list-pets" {
			t.Errorf("First request ID = %q, want %q", req.ID, "list-pets")
		}
		if req.Method != "GET" {
			t.Errorf("First request Method = %q, want %q", req.Method, "GET")
		}
	}

	// Check auth in various requests
	authChecks := map[string]string{
		"create-pet": "bearer",
		"update-pet": "basic",
		"search-pets": "apikey",
		"get-stats":   "apikey",
	}
	for _, req := range spec.Requests {
		if expectedAuth, ok := authChecks[req.ID]; ok {
			if req.Auth == nil {
				t.Errorf("%s request should have auth", req.ID)
			} else if req.Auth.Type != expectedAuth {
				t.Errorf("%s auth type = %q, want %q", req.ID, req.Auth.Type, expectedAuth)
			}
		}
	}

	// Check API key location
	for _, req := range spec.Requests {
		if req.ID == "search-pets" && req.Auth != nil && req.Auth.APIKey != nil {
			if req.Auth.APIKey.In != "header" {
				t.Errorf("search-pets API key location = %q, want %q", req.Auth.APIKey.In, "header")
			}
		}
		if req.ID == "get-stats" && req.Auth != nil && req.Auth.APIKey != nil {
			if req.Auth.APIKey.In != "query" {
				t.Errorf("get-stats API key location = %q, want %q", req.Auth.APIKey.In, "query")
			}
		}
	}

	// Check environments
	if len(spec.Environments) != 1 {
		t.Errorf("Environments count = %d, want 1", len(spec.Environments))
	} else {
		env := spec.Environments[0]
		if env.Name != "Development" {
			t.Errorf("Environment name = %q, want %q", env.Name, "Development")
		}
		if len(env.Variables) != 2 {
			t.Errorf("Environment variables count = %d, want 2", len(env.Variables))
		}
	}
}

func BenchmarkParseSpec(b *testing.B) {
	data, err := os.ReadFile("../../examples/petstore.yaml")
	if err != nil {
		b.Fatalf("Failed to read petstore.yaml: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ParseSpec(data)
		if err != nil {
			b.Fatalf("ParseSpec() error = %v", err)
		}
	}
}
