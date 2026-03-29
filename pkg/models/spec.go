// Package models defines the OpenCollection specification types.
// Based on OpenCollection spec from https://spec.opencollection.com
package models

// Spec represents the root OpenCollection specification.
type Spec struct {
	Version      string         `yaml:"version,omitempty" json:"version,omitempty"`
	Collection   Collection     `yaml:"collection" json:"collection"`
	Environments []Environment  `yaml:"environments,omitempty" json:"environments,omitempty"`
	Requests     []HttpRequest  `yaml:"requests,omitempty" json:"requests,omitempty"`
	Folders      []Folder       `yaml:"folders,omitempty" json:"folders,omitempty"`
}

// Collection contains metadata about the API collection.
type Collection struct {
	Name        string   `yaml:"name" json:"name"`
	Description string   `yaml:"description,omitempty" json:"description,omitempty"`
	Version     string   `yaml:"version,omitempty" json:"version,omitempty"`
	Authors     []Author `yaml:"authors,omitempty" json:"authors,omitempty"`
}

// Author represents a collection author.
type Author struct {
	Name  string `yaml:"name" json:"name"`
	Email string `yaml:"email,omitempty" json:"email,omitempty"`
	URL   string `yaml:"url,omitempty" json:"url,omitempty"`
}

// Environment defines a set of variables for a specific environment.
type Environment struct {
	Name      string     `yaml:"name" json:"name"`
	Variables []Variable `yaml:"variables,omitempty" json:"variables,omitempty"`
}

// Variable is a key-value pair used for templating.
type Variable struct {
	Name  string `yaml:"name" json:"name"`
	Value string `yaml:"value" json:"value"`
}

// Folder groups related requests.
type Folder struct {
	Name        string  `yaml:"name" json:"name"`
	Description string  `yaml:"description,omitempty" json:"description,omitempty"`
	Requests    []string `yaml:"requests,omitempty" json:"requests,omitempty"` // References by ID
}

// HttpRequest represents a single HTTP API endpoint.
type HttpRequest struct {
	ID          string              `yaml:"id" json:"id"`
	Name        string              `yaml:"name" json:"name"`
	Description string              `yaml:"description,omitempty" json:"description,omitempty"`
	Method      string              `yaml:"method" json:"method"` // GET, POST, PUT, DELETE, etc.
	URL         string              `yaml:"url" json:"url"`
	Headers     []HttpHeader        `yaml:"headers,omitempty" json:"headers,omitempty"`
	Params      []QueryParam        `yaml:"params,omitempty" json:"params,omitempty"`
	Auth        *Auth               `yaml:"auth,omitempty" json:"auth,omitempty"`
	Body        *Body               `yaml:"body,omitempty" json:"body,omitempty"`
	RequestBody *Schema             `yaml:"requestBody,omitempty" json:"requestBody,omitempty"`
	Response    *ResponseSchema     `yaml:"response,omitempty" json:"response,omitempty"`
	Settings    *RequestSettings    `yaml:"settings,omitempty" json:"settings,omitempty"`
}

// Schema represents a request or response body schema.
type Schema struct {
	Name        string                 `yaml:"name,omitempty" json:"name,omitempty"`
	ContentType string                 `yaml:"contentType,omitempty" json:"contentType,omitempty"`
	Type        string                 `yaml:"type,omitempty" json:"type,omitempty"` // object, array, string, etc.
	Properties  map[string]PropertyDef `yaml:"properties,omitempty" json:"properties,omitempty"`
	Required    []string               `yaml:"required,omitempty" json:"required,omitempty"`
	Description string                 `yaml:"description,omitempty" json:"description,omitempty"`
}

// PropertyDef defines a single property in a schema.
type PropertyDef struct {
	Type        string                 `yaml:"type" json:"type"`
	Format      string                 `yaml:"format,omitempty" json:"format,omitempty"`
	Description string                 `yaml:"description,omitempty" json:"description,omitempty"`
	Properties  map[string]PropertyDef `yaml:"properties,omitempty" json:"properties,omitempty"`
	Items       *PropertyDef           `yaml:"items,omitempty" json:"items,omitempty"`
	Required    bool                   `yaml:"required,omitempty" json:"required,omitempty"`
}

// ResponseSchema defines the expected response structure.
type ResponseSchema struct {
	StatusCode  map[string]Schema `yaml:"statusCode,omitempty" json:"statusCode,omitempty"`
	Default     *Schema           `yaml:"default,omitempty" json:"default,omitempty"`
	Description string            `yaml:"description,omitempty" json:"description,omitempty"`
}

// HttpHeader represents an HTTP header.
type HttpHeader struct {
	Name     string `yaml:"name" json:"name"`
	Value    string `yaml:"value" json:"value"`
	Disabled bool   `yaml:"disabled,omitempty" json:"disabled,omitempty"`
}

// QueryParam represents a URL query parameter.
type QueryParam struct {
	Name     string `yaml:"name" json:"name"`
	Value    string `yaml:"value,omitempty" json:"value,omitempty"`
	Type     string `yaml:"type,omitempty" json:"type,omitempty"` // string, integer, boolean
	Required bool   `yaml:"required,omitempty" json:"required,omitempty"`
	Disabled bool   `yaml:"disabled,omitempty" json:"disabled,omitempty"`
}

// RequestSettings contains request-specific configuration.
type RequestSettings struct {
	Timeout        int  `yaml:"timeout,omitempty" json:"timeout,omitempty"`
	FollowRedirects  bool `yaml:"followRedirects,omitempty" json:"followRedirects,omitempty"`
}

// Auth contains authentication configuration.
type Auth struct {
	Type   string      `yaml:"type" json:"type"` // basic, bearer, apikey, oauth2, etc.
	Basic  *AuthBasic  `yaml:"basic,omitempty" json:"basic,omitempty"`
	Bearer *AuthBearer `yaml:"bearer,omitempty" json:"bearer,omitempty"`
	APIKey *AuthAPIKey `yaml:"apikey,omitempty" json:"apikey,omitempty"`
}

// AuthBasic is HTTP Basic authentication.
type AuthBasic struct {
	Username string `yaml:"username" json:"username"`
	Password string `yaml:"password" json:"password"`
}

// AuthBearer is Bearer token authentication.
type AuthBearer struct {
	Token string `yaml:"token" json:"token"`
}

// AuthAPIKey is API key authentication.
type AuthAPIKey struct {
	Key    string `yaml:"key" json:"key"`
	Value  string `yaml:"value" json:"value"`
	In     string `yaml:"in,omitempty" json:"in,omitempty"` // header or query
}

// Body represents the request body.
type Body struct {
	Type    string `yaml:"type" json:"type"` // json, xml, text, form, multipart
	Content string `yaml:"content,omitempty" json:"content,omitempty"`
}

// TypeDefinition represents a schema type for request/response bodies.
type TypeDefinition struct {
	Type        string                 `yaml:"type" json:"type"` // string, integer, number, boolean, object, array
	Format      string                 `yaml:"format,omitempty" json:"format,omitempty"`
	Properties  map[string]TypeDefinition `yaml:"properties,omitempty" json:"properties,omitempty"`
	Items       *TypeDefinition        `yaml:"items,omitempty" json:"items,omitempty"`
	Required    []string               `yaml:"required,omitempty" json:"required,omitempty"`
	Description string                 `yaml:"description,omitempty" json:"description,omitempty"`
}
