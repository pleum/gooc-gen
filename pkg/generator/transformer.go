package generator

import (
	"strings"

	"github.com/pleum/gooc-gen/pkg/models"
)

// TransformSpec converts a parsed spec into template-friendly data.
func TransformSpec(spec *models.Spec) *TemplateData {
	data := &TemplateData{
		PackageName: "client",
		Spec: SpecData{
			Name:        spec.Collection.Name,
			Description: spec.Collection.Description,
			Version:     spec.Collection.Version,
			BaseURL:     "",
			Requests:    make([]RequestData, 0, len(spec.Requests)),
		},
	}

	// Try to extract base URL from environment variables
	for _, env := range spec.Environments {
		for _, v := range env.Variables {
			if v.Name == "baseUrl" || v.Name == "baseURL" {
				data.Spec.BaseURL = v.Value
				break
			}
		}
	}

	// Transform requests
	for _, req := range spec.Requests {
		reqData := transformRequest(&req)
		data.Spec.Requests = append(data.Spec.Requests, reqData)
		
		// Extract types from request/response schemas
		if req.RequestBody != nil {
			typeData := schemaToType(req.RequestBody, goMethodName(req.Name)+"Request")
			data.Spec.Types = append(data.Spec.Types, typeData)
		}
		if req.Response != nil && req.Response.Default != nil {
			typeData := schemaToType(req.Response.Default, goMethodName(req.Name)+"Response")
			data.Spec.Types = append(data.Spec.Types, typeData)
		}
	}

	return data
}

// schemaToType converts a Schema to TypeData.
func schemaToType(schema *models.Schema, name string) TypeData {
	typeData := TypeData{
		Name:        name,
		Description: schema.Description,
		Fields:      []FieldData{},
	}
	
	for propName, prop := range schema.Properties {
		field := FieldData{
			Name:        propName,
			GoName:      goFieldName(propName),
			JSONName:    propName,
			Type:        prop.Type,
			GoType:      propertyToGoType(&prop),
			IsOptional:  !prop.Required,
			Description: prop.Description,
		}
		typeData.Fields = append(typeData.Fields, field)
	}
	
	return typeData
}

// propertyToGoType converts a PropertyDef to a Go type string.
func propertyToGoType(prop *models.PropertyDef) string {
	switch prop.Type {
	case "string":
		return "string"
	case "integer":
		return "int"
	case "number":
		return "float64"
	case "boolean":
		return "bool"
	case "array":
		if prop.Items != nil {
			return "[]" + propertyToGoType(prop.Items)
		}
		return "[]interface{}"
	case "object":
		return "map[string]interface{}"
	default:
		return "string"
	}
}

// TransformSpecWithPackage converts a spec with a custom package name.
func TransformSpecWithPackage(spec *models.Spec, packageName string) *TemplateData {
	data := TransformSpec(spec)
	if packageName != "" {
		data.PackageName = packageName
	}
	return data
}

func transformRequest(req *models.HttpRequest) RequestData {
	data := RequestData{
		ID:          req.ID,
		Name:        req.Name,
		Description: req.Description,
		Method:      req.Method,
		URL:         req.URL,
		HasBody:     req.Body != nil && req.Body.Content != "",
	}

	if req.Body != nil {
		data.BodyType = req.Body.Type
	}

	// Extract auth type and API key location
	if req.Auth != nil {
		data.AuthType = req.Auth.Type
		if req.Auth.Type == "apikey" && req.Auth.APIKey != nil {
			data.AuthAPIKeyIn = req.Auth.APIKey.In
			if data.AuthAPIKeyIn == "" {
				data.AuthAPIKeyIn = "header" // default
			}
		}
	}

	// Process URL to extract path parameters
	data.Path = extractPath(req.URL)
	data.PathParams = extractPathParams(req.URL)
	data.HasParams = len(data.PathParams) > 0 || len(req.Params) > 0

	// Transform query params
	for _, p := range req.Params {
		paramType := p.Type
		if paramType == "" {
			paramType = "string"
		}
		data.QueryParams = append(data.QueryParams, ParamData{
			Name:     p.Name,
			GoName:   goFieldName(p.Name),
			Type:     paramType,
			GoType:   goType(paramType),
			Required: p.Required,
			Location: "query",
		})
	}

	// Transform headers as header params
	for _, h := range req.Headers {
		if !h.Disabled {
			data.HeaderParams = append(data.HeaderParams, ParamData{
				Name:     h.Name,
				GoName:   goFieldName(h.Name),
				Type:     "string",
				GoType:   "string",
				Location: "header",
				Value:    h.Value,
			})
		}
	}

	return data
}

// extractPath processes a URL template and extracts the path portion.
// It converts {{variable}} patterns to %s placeholders for fmt.Sprintf.
func extractPath(url string) string {
	// Handle {{baseUrl}} prefix
	if strings.Contains(url, "{{baseUrl}}") || strings.Contains(url, "{{baseURL}}") {
		// Extract path after base URL
		parts := strings.SplitN(url, "}}", 2)
		if len(parts) > 1 {
			url = parts[1]
		}
	}
	
	// Convert template variables to %s placeholders for Go
	// {{petId}} becomes %s
	for {
		start := strings.Index(url, "{{")
		if start == -1 {
			break
		}
		end := strings.Index(url[start:], "}}")
		if end == -1 {
			break
		}
		end += start
		
		varName := strings.TrimSpace(url[start+2 : end])
		// Skip baseUrl/baseURL variables
		if varName != "baseUrl" && varName != "baseURL" {
			url = url[:start] + "%s" + url[end+2:]
		} else {
			url = url[:start] + url[end+2:]
		}
	}
	
	return url
}

// extractPathParams extracts path parameters from URL template.
func extractPathParams(url string) []ParamData {
	var params []ParamData
	
	// Find all {{variable}} patterns
	for {
		start := strings.Index(url, "{{")
		if start == -1 {
			break
		}
		end := strings.Index(url[start:], "}}")
		if end == -1 {
			break
		}
		end += start
		
		varName := strings.TrimSpace(url[start+2 : end])
		// Skip baseUrl/baseURL variables
		if varName != "baseUrl" && varName != "baseURL" {
			params = append(params, ParamData{
				Name:     varName,
				GoName:   goFieldName(varName),
				Type:     "string",
				GoType:   "string",
				Location: "path",
			})
		}
		
		url = url[end+2:]
	}
	
	return params
}
