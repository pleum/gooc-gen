# gooc-gen

[![Go Report Card](https://goreportcard.com/badge/github.com/pleum/gooc-gen)](https://goreportcard.com/report/github.com/pleum/gooc-gen)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**Generate type-safe Go HTTP clients from OpenCollection YAML specifications.**

gooc-gen parses [OpenCollection](https://spec.opencollection.com) YAML API specs and generates idiomatic Go HTTP client code with zero runtime dependencies (stdlib only).

## Features

- ✅ **YAML Parsing** - Parse and validate OpenCollection specs
- ✅ **Type-Safe Generation** - Generate Go structs and methods
- ✅ **Multiple Auth Types** - Bearer, Basic, API Key (header/query)
- ✅ **Path & Query Params** - Automatic parameter handling
- ✅ **Zero Dependencies** - Generated code uses only stdlib
- ✅ **Go fmt Compatible** - Generated code passes gofmt
- ✅ **Context Support** - Full context.Context support
- ✅ **Error Handling** - Typed errors with status code helpers

## Quick Start

### Install

```bash
go install github.com/pleum/gooc-gen@latest
```

### Create a Spec

```yaml
# api.yaml
version: "1.0"
collection:
  name: Pet Store API

requests:
  - id: list-pets
    name: List Pets
    method: GET
    url: "{{baseUrl}}/pets"
    
  - id: get-pet
    name: Get Pet
    method: GET
    url: "{{baseUrl}}/pets/{{petId}}"
```

### Generate Client

```bash
gooc-gen generate --file api.yaml --output ./client --package petstore
```

### Use the Client

```go
package main

import (
    "context"
    "log"
    
    "myproject/client"
)

func main() {
    c := petstore.NewClient(
        petstore.WithBaseURL("https://api.petstore.com"),
        petstore.WithBearerToken("my-token"),
    )
    
    resp, err := c.GetPet(context.Background(), "123")
    if err != nil {
        log.Fatal(err)
    }
    defer resp.Body.Close()
    
    // Handle response...
}
```

## Commands

```bash
# Parse and validate a spec
gooc-gen parse --file spec.yaml

# Generate Go client
gooc-gen generate --file spec.yaml --output ./generated --package client

# See all options
gooc-gen --help
```

## Documentation

- **[Usage Guide](USAGE.md)** - Complete usage documentation
- **[Examples](examples/)** - Sample specs and generated clients
- **[OpenCollection Spec](https://spec.opencollection.com)** - YAML format reference

## Example Generated Code

```go
// Generated client for Pet Store API
package petstore

import (
    "context"
    "fmt"
    "net/http"
)

type Client struct {
    baseURL    string
    httpClient *http.Client
}

type ClientOption func(*Client)

func WithBaseURL(url string) ClientOption {
    return func(c *Client) { c.baseURL = url }
}

func NewClient(opts ...ClientOption) *Client {
    c := &Client{httpClient: &http.Client{}}
    for _, opt := range opts { opt(c) }
    return c
}

// GetPet Returns a pet by ID
func (c *Client) GetPet(ctx context.Context, petid string) (*http.Response, error) {
    path := fmt.Sprintf("/pets/%s", petid)
    req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+path, nil)
    if err != nil {
        return nil, err
    }
    return c.httpClient.Do(req)
}
```

## Project Structure

```
gooc-gen/
├── cmd/gooc-gen/        # CLI entry point
├── pkg/
│   ├── models/          # OpenCollection spec types
│   ├── parser/          # YAML parser & validation
│   └── generator/       # Go code generator
├── examples/            # Example specs & usage
└── tests/               # Integration & golden tests
```

## Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test ./... -cover

# Update golden files
UPDATE_GOLDEN=1 go test ./tests/...
```

## Supported Features

| Feature | Status |
|---------|--------|
| HTTP Methods (GET, POST, PUT, DELETE, PATCH) | ✅ |
| Path Parameters (`/pets/{{id}}`) | ✅ |
| Query Parameters (`?limit=10`) | ✅ |
| Request Headers | ✅ |
| Bearer Token Auth | ✅ |
| Basic Auth | ✅ |
| API Key (Header) | ✅ |
| API Key (Query) | ✅ |
| JSON Request/Response | ✅ |
| Custom HTTP Client | ✅ |
| Context Support | ✅ |
| Error Types & Helpers | ✅ |
| Template Customization | 🚧 |
| Response Struct Generation | 🚧 |

Legend: ✅ Complete | 🚧 Planned

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

Please read [USAGE.md](USAGE.md) for development setup.

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Acknowledgments

- [OpenCollection](https://spec.opencollection.com) for the YAML spec format
- [urfave/cli](https://github.com/urfave/cli) for CLI framework
