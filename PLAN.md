# gooc-gen: OpenCollection Client Generator

## Overview

gooc-gen is a Go-based code generator that:
1. Parses OpenCollection YAML API specifications
2. Generates idiomatic Go HTTP clients for calling those APIs

**Reference Spec:** https://spec.opencollection.com

---

## Goals

### Primary Goals
- [x] Parse OpenCollection YAML spec format into Go structs
- [x] Generate type-safe Go HTTP clients from API specifications
- [ ] Support all OpenCollection API patterns (REST, parameters, auth, etc.)

### Secondary Goals
- [x] Clean, idiomatic Go output (gofmt-compatible)
- [x] Minimal external dependencies in generated code
- [ ] Extensible architecture for custom templates

---

## Architecture

### Components

```
┌─────────────────┐     ┌──────────────────┐     ┌─────────────────┐
│  OpenCollection │ ──▶ │   YAML Parser      │ ──▶ │  Go Code Gen    │
│  YAML Spec      │     │  (gooc-gen parse) │     │  (gooc-gen gen) │
└─────────────────┘     └──────────────────┘     └─────────────────┘
                                                             │
                                                             ▼
                                                  ┌─────────────────┐
                                                  │ Generated Go    │
                                                  │ HTTP Client     │
                                                  └─────────────────┘
```

### Key Modules

1. **Parser** (`/parser`)
   - YAML unmarshaling into AST/models
   - Validation of OpenCollection spec
   - Error reporting with line numbers

2. **Generator** (`/generator`)
   - Template engine (text/template)
   - Client code generation
   - Request/response type generation

3. **CLI** (`/cmd/gooc-gen`)
   - `parse` - validate and dump spec
   - `generate` - produce Go client code
   - Config file support

---

## Project Structure

```
gooc-gen/
├── cmd/gooc-gen/        # CLI entry point
├── pkg/
│   ├── parser/          # YAML → Go models
│   ├── models/          # OpenCollection AST types
│   ├── generator/       # Go code generation
│   └── templates/       # Codegen templates
├── examples/            # Sample specs & outputs
├── tests/              # Integration tests
└── go.mod
```

---

## Implementation Phases

### Phase 1: Foundation

#### 1.1 Project Setup
- [x] Initialize Go module (`go mod init github.com/yourname/gooc-gen`)
- [x] Create project directory structure (cmd/, pkg/, examples/)
- [x] Add `.gitignore` for Go projects
- [x] Install dependencies (`urfave/cli/v3`, `yaml.v3`)

#### 1.2 OpenCollection Models
- [x] Study OpenCollection spec format at https://spec.opencollection.com
- [x] Define core types: `Spec`, `Collection`, `HttpRequest`, `Variable`
- [x] Define field types: `Auth`, `Body`, `TypeDefinition`
- [x] Add YAML struct tags for unmarshaling
- [x] Create test fixtures with sample YAML specs

#### 1.3 YAML Parser
- [x] Create `pkg/parser/parser.go` with `ParseSpec(data []byte) (*Spec, error)`
- [x] Implement YAML unmarshaling into model structs
- [x] Add validation: required fields, type checking
- [x] Add error messages with line number context (ParseError with Line/Column)
- [x] Write unit tests for parser

#### 1.4 CLI Scaffold
- [x] Create `cmd/gooc-gen/main.go` with urfave/cli app
- [x] Implement `parse` command: validate spec file, print parsed output
- [x] Add flags: `--file` for spec path, `--json` for JSON output
- [x] Implement `generate` command stub (Phase 2 will complete)
- [x] Add basic error handling and help text
- [x] Test CLI manually with sample spec

---

### Phase 2: Core Generation

#### 2.1 Template Engine
- [x] Create `pkg/generator/generator.go`
- [x] Set up `text/template` with custom functions
- [x] Create `pkg/templates/client.go.tmpl` for client code
- [x] Create `pkg/templates/types.go.tmpl` for type definitions

#### 2.2 Client Generation
- [x] Generate client struct with `*http.Client` field
- [x] Generate constructor `NewClient(baseURL string) *Client`
- [x] Generate method functions per endpoint
- [x] Add imports section generation

#### 2.3 Request/Response Types
- [x] Generate Go structs from spec schemas
- [x] Add JSON tags to struct fields
- [x] Handle nested objects and arrays
- [x] Handle primitive types (string, int, bool, float64)

#### 2.4 Parameter Handling
- [x] Path parameter substitution in URL templates
- [x] Query parameter encoding (url.Values)
- [x] Header parameter setting
- [ ] Required vs optional parameter handling

#### 2.5 HTTP Implementation
- [x] Build request URL with base + path
- [x] Set HTTP method (GET, POST, PUT, DELETE, etc.)
- [x] Execute HTTP request via `http.Client.Do`
- [x] Handle response status codes (400+ returns APIError)
- [x] Return response body/error appropriately

---

### Phase 3: Advanced Features

#### 3.1 Authentication
- [x] API Key auth (header or query param)
- [x] Bearer token auth
- [x] Basic auth (username/password)
- [x] Configurable auth via client options

#### 3.2 Body Handling
- [x] JSON request body marshaling (via generated types)
- [x] JSON response body unmarshaling (via generated types)
- [x] Content-Type header setting
- [x] Empty body handling for GET/DELETE

#### 3.3 Error Handling
- [x] Define custom error types (APIError)
- [x] HTTP status code error mapping (IsStatusCode helper)
- [ ] Validation error formatting
- [x] Error wrapping with context (fmt.Errorf with %w)

#### 3.4 Optional Features
- [ ] Timeout configuration
- [ ] Retry logic with exponential backoff
- [ ] Request/response logging hooks

---

### Phase 4: Polish

#### 4.1 Testing
- [x] Unit tests for all parser functions (>80% coverage)
- [x] Unit tests for generator functions (>80% coverage)
- [x] Integration tests with httptest mock server
- [x] Golden file tests for generated code comparison

#### 4.2 Examples
- [x] Create `examples/petstore.yaml` sample spec
- [x] Generate example client code
- [x] Add example usage in `examples/README.md`
- [x] Ensure generated examples compile

#### 4.3 Documentation
- [x] Add Go doc comments to all exported types
- [x] Create USAGE.md with command examples
- [ ] Document template customization
- [ ] Add architecture decision records (ADRs)

#### 4.4 Release
- [x] Add version flag (`--version`)
- [x] Create GitHub Actions CI workflow
- [x] Add goreleaser config for binary releases
- [x] Tag v0.1.0 release (via CI/CD)
- [x] Update go install instructions in README

---

## OpenCollection Spec Understanding

### Key Concepts to Parse

| Concept | Go Representation |
|---------|-------------------|
| API endpoints | `[]Endpoint` with path, method |
| Parameters | `[]Parameter` with name, type, location (path/query/header) |
| Request/Response bodies | Go structs with JSON tags |
| Authentication | Interface with implementations |
| Types (string, int, etc.) | Go primitive types |
| Arrays/Objects | Go slices and structs |

---

## Dependencies

### Runtime Dependencies
- `gopkg.in/yaml.v3` - YAML parsing
- `github.com/urfave/cli/v3` - CLI framework

### Generated Code Dependencies
- `net/http` - Standard library only (goal)
- `encoding/json` - JSON marshaling

---

## Deliverables

1. **Binary:** `go install github.com/yourname/gooc-gen@latest`
2. **Generated Client:** Zero-dependency (stdlib) HTTP client code
3. **Documentation:** Usage examples and spec guide
4. **Tests:** >80% coverage on parser and generator

---

## Success Criteria

- [ ] Successfully parse official OpenCollection example specs
- [x] Generated code compiles without warnings
- [x] Generated clients can make real API calls (via integration test)
- [x] `gofmt` produces no changes on generated code

---

## Next Steps

1. Study https://spec.opencollection.com thoroughly
2. Create initial Go module and parser models
3. Implement YAML → Go struct mapping
4. Build first code generator prototype
