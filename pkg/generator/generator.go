package generator

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"strings"
	"text/template"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

// Generator handles code generation from parsed specs.
type Generator struct {
	packageName string
	tmpl        *template.Template
}

// NewGenerator creates a new code generator with the given package name.
func NewGenerator(packageName string) (*Generator, error) {
	if packageName == "" {
		packageName = "client"
	}

	// Create template with custom functions
	funcMap := template.FuncMap{
		"goType":        goType,
		"goFieldName":   goFieldName,
		"goMethodName":  goMethodName,
		"goVarName":     goVarName,
		"stripBraces":   stripBraces,
		"hasBraces":     hasBraces,
		"extractVar":    extractVar,
		"lower":         strings.ToLower,
		"upper":         strings.ToUpper,
		"title":         strings.Title,
		"camelCase":     toCamelCase,
	}

	tmpl, err := template.New("generator").Funcs(funcMap).ParseFS(templateFS, "templates/*.tmpl")
	if err != nil {
		return nil, fmt.Errorf("failed to parse templates: %w", err)
	}

	return &Generator{
		packageName: packageName,
		tmpl:        tmpl,
	}, nil
}

// GenerateClient generates the complete client code.
func (g *Generator) GenerateClient(data *TemplateData) ([]byte, error) {
	var buf bytes.Buffer
	if err := g.tmpl.ExecuteTemplate(&buf, "client.go.tmpl", data); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}

	// Format the generated code
	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		// Return unformatted with error for debugging
		return nil, fmt.Errorf("gofmt failed: %w\n\nGenerated code:\n%s", err, buf.String())
	}

	return formatted, nil
}

// GenerateTypes generates the type definitions.
func (g *Generator) GenerateTypes(data *TemplateData) ([]byte, error) {
	if len(data.Spec.Types) == 0 {
		return nil, nil // No types to generate
	}

	var buf bytes.Buffer
	if err := g.tmpl.ExecuteTemplate(&buf, "types.go.tmpl", data); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}

	// Format the generated code
	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("gofmt failed: %w\n\nGenerated code:\n%s", err, buf.String())
	}

	return formatted, nil
}

// TemplateData holds the data passed to templates.
type TemplateData struct {
	PackageName string
	Spec        SpecData
}

// SpecData is the processed spec for template rendering.
type SpecData struct {
	Name        string
	Description string
	Version     string
	BaseURL     string
	Requests    []RequestData
	Types       []TypeData
}

// TypeData represents a generated Go struct type.
type TypeData struct {
	Name        string
	Description string
	Fields      []FieldData
}

// FieldData represents a single field in a generated struct.
type FieldData struct {
	Name        string
	GoName      string
	JSONName    string
	Type        string
	GoType      string
	IsOptional  bool
	Description string
}

// RequestData represents a single API endpoint for code generation.
type RequestData struct {
	ID             string
	Name           string
	Description    string
	Method         string
	URL            string
	Path           string // Processed path with template vars
	HasParams      bool
	PathParams     []ParamData
	QueryParams    []ParamData
	HeaderParams   []ParamData
	HasBody        bool
	BodyType       string
	AuthType       string
	AuthAPIKeyIn   string // "header" or "query"
}

// ParamData represents a URL or query parameter.
type ParamData struct {
	Name     string
	GoName   string
	Type     string
	GoType   string
	Required bool
	Location string // path, query, header
	Value    string // for headers
}

// Helper functions for templates

func goType(t string) string {
	switch strings.ToLower(t) {
	case "string":
		return "string"
	case "integer", "int":
		return "int"
	case "number", "float":
		return "float64"
	case "boolean", "bool":
		return "bool"
	case "array":
		return "[]interface{}"
	case "object":
		return "map[string]interface{}"
	default:
		return "string"
	}
}

func goFieldName(name string) string {
	// Convert to exported Go field name
	return toCamelCase(name)
}

// goVarName converts a name to a safe Go variable name (unexported, avoids reserved words)
func goVarName(name string) string {
	// Reserved Go keywords to avoid
	reserved := map[string]bool{
		"break": true, "default": true, "func": true, "interface": true,
		"select": true, "case": true, "defer": true, "go": true,
		"map": true, "struct": true, "chan": true, "else": true,
		"goto": true, "package": true, "switch": true, "const": true,
		"fallthrough": true, "if": true, "range": true, "type": true,
		"continue": true, "for": true, "import": true, "return": true,
		"var": true,
	}
	
	name = strings.ToLower(name)
	if reserved[name] {
		return name + "_"
	}
	return name
}

func goMethodName(name string) string {
	// Convert request name/ID to exported Go method name
	return toCamelCase(name)
}

func toCamelCase(s string) string {
	// Convert snake_case or kebab-case to CamelCase
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '_' || r == '-' || r == ' '
	})
	for i, p := range parts {
		parts[i] = strings.Title(strings.ToLower(p))
	}
	return strings.Join(parts, "")
}

func stripBraces(s string) string {
	// Remove {{ and }} from template variables
	s = strings.ReplaceAll(s, "{{", "")
	s = strings.ReplaceAll(s, "}}", "")
	return strings.TrimSpace(s)
}

func hasBraces(s string) bool {
	return strings.Contains(s, "{{") && strings.Contains(s, "}}")
}

func extractVar(s string) string {
	// Extract first {{variable}} from string
	start := strings.Index(s, "{{")
	end := strings.Index(s, "}}")
	if start == -1 || end == -1 || end <= start {
		return ""
	}
	return strings.TrimSpace(s[start+2 : end])
}
