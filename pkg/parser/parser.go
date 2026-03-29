// Package parser handles parsing of OpenCollection YAML specifications.
package parser

import (
	"fmt"
	"io"

	"github.com/pleum/gooc-gen/pkg/models"
	"gopkg.in/yaml.v3"
)

// ParseError represents a parsing error with line number context.
type ParseError struct {
	Line    int
	Column  int
	Message string
	Cause   error
}

// Error implements the error interface.
func (e *ParseError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("parse error at line %d, col %d: %s", e.Line, e.Column, e.Message)
	}
	return fmt.Sprintf("parse error: %s", e.Message)
}

// Unwrap returns the underlying error.
func (e *ParseError) Unwrap() error {
	return e.Cause
}

// ParseSpec parses YAML data into a Spec model.
func ParseSpec(data []byte) (*models.Spec, error) {
	var spec models.Spec
	
	// First, try to unmarshal with line number tracking
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, &ParseError{
			Message: fmt.Sprintf("failed to parse YAML: %v", err),
			Cause:   err,
		}
	}
	
	// Decode into our struct
	if err := root.Decode(&spec); err != nil {
		return nil, &ParseError{
			Message: fmt.Sprintf("failed to decode spec: %v", err),
			Cause:   err,
		}
	}
	
	// Validate with context
	if err := ValidateSpec(&spec); err != nil {
		// Try to find the line number for the error
		line, col := findErrorLocation(&root, err)
		return nil, &ParseError{
			Line:    line,
			Column:  col,
			Message: err.Error(),
			Cause:   err,
		}
	}
	
	return &spec, nil
}

// ParseSpecFromReader reads and parses YAML from an io.Reader.
func ParseSpecFromReader(r io.Reader) (*models.Spec, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, &ParseError{
			Message: fmt.Sprintf("failed to read spec: %v", err),
			Cause:   err,
		}
	}
	return ParseSpec(data)
}

// ValidateSpec checks if the parsed spec is valid.
func ValidateSpec(spec *models.Spec) error {
	if spec.Collection.Name == "" {
		return fmt.Errorf("collection name is required")
	}
	
	for i, req := range spec.Requests {
		if req.ID == "" {
			return fmt.Errorf("request at index %d: id is required", i)
		}
		if req.Name == "" {
			return fmt.Errorf("request at index %d: name is required", i)
		}
		if req.Method == "" {
			return fmt.Errorf("request at index %d: method is required", i)
		}
		if req.URL == "" {
			return fmt.Errorf("request at index %d: url is required", i)
		}
		
		// Validate HTTP method
		validMethods := map[string]bool{
			"GET": true, "POST": true, "PUT": true, "DELETE": true,
			"PATCH": true, "HEAD": true, "OPTIONS": true,
		}
		if !validMethods[req.Method] {
			return fmt.Errorf("request %q: invalid HTTP method %q", req.ID, req.Method)
		}
	}
	
	return nil
}

// findErrorLocation attempts to find the line/column for a validation error.
func findErrorLocation(root *yaml.Node, err error) (int, int) {
	// This is a simplified version - in production, you'd map error messages
	// to specific YAML paths and find their line numbers
	if root.Kind == yaml.DocumentNode && len(root.Content) > 0 {
		return root.Content[0].Line, root.Content[0].Column
	}
	return root.Line, root.Column
}
