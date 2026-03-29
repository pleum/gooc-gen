package generator

import (
	"os"
	"strings"
	"testing"

	"github.com/pleum/gooc-gen/pkg/parser"
)

func TestNewGenerator(t *testing.T) {
	tests := []struct {
		name        string
		packageName string
		wantErr     bool
	}{
		{
			name:        "with package name",
			packageName: "petstore",
			wantErr:     false,
		},
		{
			name:        "empty package name defaults to client",
			packageName: "",
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen, err := NewGenerator(tt.packageName)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewGenerator() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil {
				return
			}
			if gen == nil {
				t.Error("NewGenerator() returned nil")
			}
		})
	}
}

func TestTransformSpec(t *testing.T) {
	yaml := `
version: "1.0"
collection:
  name: Test API
  description: A test API
environments:
  - name: dev
    variables:
      - name: baseUrl
        value: https://api.example.com
requests:
  - id: get-item
    name: Get Item
    method: GET
    url: "{{baseUrl}}/items/{{itemId}}"
    headers:
      - name: Accept
        value: application/json
`

	spec, err := parser.ParseSpec([]byte(yaml))
	if err != nil {
		t.Fatalf("ParseSpec() error = %v", err)
	}

	data := TransformSpec(spec)

	if data.PackageName != "client" {
		t.Errorf("PackageName = %q, want %q", data.PackageName, "client")
	}
	if data.Spec.Name != "Test API" {
		t.Errorf("Spec.Name = %q, want %q", data.Spec.Name, "Test API")
	}
	if data.Spec.BaseURL != "https://api.example.com" {
		t.Errorf("Spec.BaseURL = %q, want %q", data.Spec.BaseURL, "https://api.example.com")
	}
	if len(data.Spec.Requests) != 1 {
		t.Fatalf("Spec.Requests count = %d, want 1", len(data.Spec.Requests))
	}

	req := data.Spec.Requests[0]
	if req.ID != "get-item" {
		t.Errorf("Request.ID = %q, want %q", req.ID, "get-item")
	}
	if req.Method != "GET" {
		t.Errorf("Request.Method = %q, want %q", req.Method, "GET")
	}
	if len(req.PathParams) != 1 {
		t.Errorf("PathParams count = %d, want 1", len(req.PathParams))
	}
	if len(req.HeaderParams) != 1 {
		t.Errorf("HeaderParams count = %d, want 1", len(req.HeaderParams))
	}
}

func TestTransformSpecWithPackage(t *testing.T) {
	yaml := `
version: "1.0"
collection:
  name: Test
requests: []
`

	spec, _ := parser.ParseSpec([]byte(yaml))
	data := TransformSpecWithPackage(spec, "mypackage")

	if data.PackageName != "mypackage" {
		t.Errorf("PackageName = %q, want %q", data.PackageName, "mypackage")
	}
}

func TestGenerateClient(t *testing.T) {
	// Read petstore example
	data, err := os.ReadFile("../../examples/petstore.yaml")
	if err != nil {
		t.Fatalf("Failed to read petstore.yaml: %v", err)
	}

	spec, err := parser.ParseSpec(data)
	if err != nil {
		t.Fatalf("ParseSpec() error = %v", err)
	}

	gen, err := NewGenerator("petstore")
	if err != nil {
		t.Fatalf("NewGenerator() error = %v", err)
	}

	templateData := TransformSpecWithPackage(spec, "petstore")
	code, err := gen.GenerateClient(templateData)
	if err != nil {
		t.Fatalf("GenerateClient() error = %v", err)
	}

	// Check that generated code contains expected elements
	codeStr := string(code)

	// Check package declaration
	if !strings.Contains(codeStr, "package petstore") {
		t.Error("Generated code missing correct package declaration")
	}

	// Check Client struct
	if !strings.Contains(codeStr, "type Client struct") {
		t.Error("Generated code missing Client struct")
	}

	// Check NewClient function
	if !strings.Contains(codeStr, "func NewClient") {
		t.Error("Generated code missing NewClient function")
	}

	// Check method generation for each request
	expectedMethods := []string{
		"ListAllPets",
		"SearchPetsByName",
		"GetAPetById",
		"CreateANewPet",
		"UpdateAPet",
		"DeleteAPet",
		"GetPetStatistics",
	}
	for _, method := range expectedMethods {
		if !strings.Contains(codeStr, "func (c *Client) "+method) {
			t.Errorf("Generated code missing method: %s", method)
		}
	}

	// Check bearer token support
	if !strings.Contains(codeStr, "bearerToken") {
		t.Error("Generated code missing bearerToken field")
	}
	if !strings.Contains(codeStr, "WithBearerToken") {
		t.Error("Generated code missing WithBearerToken option")
	}

	// Check basic auth support
	if !strings.Contains(codeStr, "username string") {
		t.Error("Generated code missing username field for basic auth")
	}
	if !strings.Contains(codeStr, "WithBasicAuth") {
		t.Error("Generated code missing WithBasicAuth option")
	}

	// Check API key support
	if !strings.Contains(codeStr, "apiKey") {
		t.Error("Generated code missing apiKey field")
	}
	if !strings.Contains(codeStr, "WithAPIKey") {
		t.Error("Generated code missing WithAPIKey option")
	}

	// Check fmt.Sprintf for path parameters
	if !strings.Contains(codeStr, `fmt.Sprintf("/pets/%s"`) {
		t.Error("Generated code missing fmt.Sprintf for path params")
	}

	// Check query parameters
	if !strings.Contains(codeStr, "strconv.Itoa(limit)") {
		t.Error("Generated code missing query param encoding for integers")
	}

	// Check reserved keyword escaping (type -> type_)
	if !strings.Contains(codeStr, "type_ string") {
		t.Error("Generated code should escape 'type' keyword as 'type_'")
	}

	// Check query.Set for search params
	if !strings.Contains(codeStr, `query.Set("q", q)`) {
		t.Error("Generated code missing query param setting for 'q'")
	}

	// Check API key in header
	if !strings.Contains(codeStr, "req.Header.Set(c.apiKeyName, c.apiKey)") {
		t.Error("Generated code missing API key header setting")
	}

	// Check API key in query
	if !strings.Contains(codeStr, "query.Set(c.apiKeyName, c.apiKey)") {
		t.Error("Generated code missing API key query setting")
	}
}

func TestGoType(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"string", "string"},
		{"integer", "int"},
		{"int", "int"},
		{"number", "float64"},
		{"float", "float64"},
		{"boolean", "bool"},
		{"bool", "bool"},
		{"array", "[]interface{}"},
		{"object", "map[string]interface{}"},
		{"unknown", "string"},
		{"STRING", "string"}, // case insensitive
	}

	for _, tt := range tests {
		result := goType(tt.input)
		if result != tt.expected {
			t.Errorf("goType(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestToCamelCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"list-pets", "ListPets"},
		{"get_pet_by_id", "GetPetById"},
		{"create new user", "CreateNewUser"},
		{"simple", "Simple"},
		{"API-Key", "ApiKey"},
	}

	for _, tt := range tests {
		result := toCamelCase(tt.input)
		if result != tt.expected {
			t.Errorf("toCamelCase(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestGoVarName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"name", "name"},
		{"type", "type_"},      // reserved keyword
		{"package", "package_"}, // reserved keyword
		{"q", "q"},
		{"limit", "limit"},
		{"func", "func_"},      // reserved keyword
	}

	for _, tt := range tests {
		result := goVarName(tt.input)
		if result != tt.expected {
			t.Errorf("goVarName(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestExtractPath(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"{{baseUrl}}/pets", "/pets"},
		{"{{baseUrl}}/pets/{{petId}}", "/pets/%s"},
		{"{{baseURL}}/users/{{userId}}/posts/{{postId}}", "/users/%s/posts/%s"},
		{"/simple/path", "/simple/path"},
		{"{{baseUrl}}", ""},
	}

	for _, tt := range tests {
		result := extractPath(tt.input)
		if result != tt.expected {
			t.Errorf("extractPath(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestExtractPathParams(t *testing.T) {
	tests := []struct {
		input         string
		expectedCount int
		expectedNames []string
	}{
		{"{{baseUrl}}/pets/{{petId}}", 1, []string{"petId"}},
		{"{{baseUrl}}/users/{{userId}}/posts/{{postId}}", 2, []string{"userId", "postId"}},
		{"{{baseUrl}}/simple", 0, nil},
		{"/no/vars", 0, nil},
	}

	for _, tt := range tests {
		params := extractPathParams(tt.input)
		if len(params) != tt.expectedCount {
			t.Errorf("extractPathParams(%q) count = %d, want %d", tt.input, len(params), tt.expectedCount)
			continue
		}
		for i, name := range tt.expectedNames {
			if i < len(params) && params[i].Name != name {
				t.Errorf("extractPathParams(%q)[%d].Name = %q, want %q", tt.input, i, params[i].Name, name)
			}
		}
	}
}

func TestGenerateTypes(t *testing.T) {
	// Parse petstore example which has schemas
	data, err := os.ReadFile("../../examples/petstore.yaml")
	if err != nil {
		t.Fatalf("Failed to read petstore.yaml: %v", err)
	}

	spec, err := parser.ParseSpec(data)
	if err != nil {
		t.Fatalf("ParseSpec() error = %v", err)
	}

	gen, err := NewGenerator("petstore")
	if err != nil {
		t.Fatalf("NewGenerator() error = %v", err)
	}

	templateData := TransformSpecWithPackage(spec, "petstore")
	
	// Generate types
	typesCode, err := gen.GenerateTypes(templateData)
	if err != nil {
		t.Fatalf("GenerateTypes() error = %v", err)
	}

	if typesCode == nil {
		t.Fatal("GenerateTypes() returned nil, expected types")
	}

	// Check that generated types contain expected structs
	codeStr := string(typesCode)

	expectedTypes := []string{
		"GetAPetByIdResponse",
		"CreateANewPetRequest",
		"CreateANewPetResponse",
	}
	for _, typeName := range expectedTypes {
		if !strings.Contains(codeStr, "type "+typeName+" struct") {
			t.Errorf("Generated types missing: %s", typeName)
		}
	}

	// Check JSON tags
	if !strings.Contains(codeStr, "`json:\"id,omitempty\"`") {
		t.Error("Generated types should have proper JSON tags with omitempty for optional fields")
	}

	// Check slice types
	if !strings.Contains(codeStr, "Tags []string") {
		t.Error("Generated types should handle array/slice types correctly")
	}

	// Check helper functions
	if !strings.Contains(codeStr, "func StringPtr") {
		t.Error("Generated types should include StringPtr helper")
	}
}

func TestGenerateTypes_NoTypes(t *testing.T) {
	// Create a spec without schemas
	yaml := `
version: "1.0"
collection:
  name: Simple API
requests:
  - id: simple
    name: Simple
    method: GET
    url: "{{baseUrl}}/simple"
`

	spec, err := parser.ParseSpec([]byte(yaml))
	if err != nil {
		t.Fatalf("ParseSpec() error = %v", err)
	}

	gen, err := NewGenerator("client")
	if err != nil {
		t.Fatalf("NewGenerator() error = %v", err)
	}

	templateData := TransformSpec(spec)
	
	// Generate types - should return nil when no schemas
	typesCode, err := gen.GenerateTypes(templateData)
	if err != nil {
		t.Fatalf("GenerateTypes() error = %v", err)
	}

	if typesCode != nil {
		t.Error("GenerateTypes() should return nil when no types are defined")
	}
}

func BenchmarkGenerateClient(b *testing.B) {
	data, err := os.ReadFile("../../examples/petstore.yaml")
	if err != nil {
		b.Fatalf("Failed to read petstore.yaml: %v", err)
	}

	spec, _ := parser.ParseSpec(data)
	gen, _ := NewGenerator("petstore")
	templateData := TransformSpec(spec)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := gen.GenerateClient(templateData)
		if err != nil {
			b.Fatalf("GenerateClient() error = %v", err)
		}
	}
}
