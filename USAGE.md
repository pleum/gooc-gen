# gooc-gen Usage Guide

gooc-gen is a Go HTTP client generator for OpenCollection YAML specifications.

## Installation

```bash
go install github.com/pleum/gooc-gen@latest
```

Or download a pre-built binary from the [releases page](https://github.com/pleum/gooc-gen/releases).

## Quick Start

### 1. Create an OpenCollection Spec

Create a file named `api.yaml`:

```yaml
version: "1.0"
collection:
  name: My API
  description: An example API

requests:
  - id: list-items
    name: List Items
    method: GET
    url: "{{baseUrl}}/items"
    
  - id: get-item
    name: Get Item
    method: GET
    url: "{{baseUrl}}/items/{{itemId}}"
```

### 2. Parse and Validate

```bash
gooc-gen parse --file api.yaml
```

Output:
```
✓ Successfully parsed: api.yaml

Collection: My API
Description: An example API

Requests: 2
  - [GET] list-items: List Items
  - [GET] get-item: Get Item
```

### 3. Generate the Client

```bash
gooc-gen generate --file api.yaml --output ./client --package myapi
```

### 4. Use the Generated Client

```go
package main

import (
    "context"
    "log"
    "myproject/client"
)

func main() {
    c := client.NewClient(
        client.WithBaseURL("https://api.example.com"),
    )
    
    resp, err := c.ListItems(context.Background())
    if err != nil {
        log.Fatal(err)
    }
    defer resp.Body.Close()
    
    // Process response...
}
```

## Commands

### `parse` - Validate and Inspect

Validate an OpenCollection spec and display its contents:

```bash
# Basic parse
gooc-gen parse --file spec.yaml

# Output as JSON
gooc-gen parse --file spec.yaml --json
```

### `generate` - Generate Go Client

Generate a Go HTTP client from a spec:

```bash
gooc-gen generate --file spec.yaml [options]

Options:
  --file, -f       Path to OpenCollection YAML spec (required)
  --output, -o     Output directory for generated code (default: ./generated)
  --package, -p    Package name for generated code (default: client)
  --help, -h       Show help
  --version, -v    Print version
```

## OpenCollection Spec Format

### Basic Structure

```yaml
version: "1.0"                          # Spec version
collection:
  name: API Name                        # Required: API name
  description: API Description          # Optional
  version: "1.0.0"                    # Optional
  authors:                            # Optional
    - name: John Doe
      email: john@example.com

environments:                         # Optional: Variable sets
  - name: Development
    variables:
      - name: baseUrl
        value: http://localhost:8080

requests:                           # Required: API endpoints
  - id: unique-request-id           # Required
    name: Human Readable Name       # Required
    description: What it does         # Optional
    method: GET                     # Required: HTTP method
    url: "{{baseUrl}}/path"          # Required: URL template
    headers:                        # Optional
      - name: Accept
        value: application/json
    params:                         # Optional: Query params
      - name: limit
        type: integer
    auth:                           # Optional: Authentication
      type: bearer                  # bearer | basic | apikey
      bearer:
        token: "{{apiKey}}"
    body:                           # Optional: Request body
      type: json
      content: '{"key": "value"}'
```

### URL Templates

Use `{{variable}}` syntax for dynamic values:

```yaml
url: "{{baseUrl}}/pets/{{petId}}"
```

Special variables:
- `{{baseUrl}}` / `{{baseURL}}` - Base API URL (set via `WithBaseURL` option)
- `{{petId}}` / `{{userId}}` - Path parameters (become function arguments)

### Authentication

#### Bearer Token

```yaml
auth:
  type: bearer
  bearer:
    token: "{{apiKey}}"
```

Go usage:
```go
client := myapi.NewClient(
    myapi.WithBearerToken("eyJhbGci..."),
)
```

#### Basic Auth

```yaml
auth:
  type: basic
  basic:
    username: admin
    password: "{{password}}"
```

Go usage:
```go
client := myapi.NewClient(
    myapi.WithBasicAuth("admin", "secret123"),
)
```

#### API Key (Header)

```yaml
auth:
  type: apikey
  apikey:
    key: X-API-Key
    value: "{{apiKey}}"
    in: header
```

Go usage:
```go
client := myapi.NewClient(
    myapi.WithAPIKeyInHeader("X-API-Key", "secret-key"),
)
```

#### API Key (Query)

```yaml
auth:
  type: apikey
  apikey:
    key: api_key
    value: "{{apiKey}}"
    in: query
```

Go usage:
```go
client := myapi.NewClient(
    myapi.WithAPIKeyInQuery("api_key", "secret-key"),
)
```

### Query Parameters

```yaml
params:
  - name: limit
    type: integer
    required: false
  - name: q
    type: string
    required: true
```

Generated method signature:
```go
func (c *Client) SearchItems(ctx context.Context, limit int, q string) (*http.Response, error)
```

## Generated Client Features

### Client Options

```go
client := myapi.NewClient(
    // Set base URL
    myapi.WithBaseURL("https://api.example.com"),
    
    // Custom HTTP client
    myapi.WithHTTPClient(&http.Client{
        Timeout: 60 * time.Second,
    }),
    
    // Default headers
    myapi.WithHeader("User-Agent", "MyApp/1.0"),
    
    // Authentication
    myapi.WithBearerToken("token"),
    myapi.WithBasicAuth("user", "pass"),
    myapi.WithAPIKeyInHeader("X-Key", "value"),
)
```

### Error Handling

```go
resp, err := client.GetItem(ctx, "123")
if err != nil {
    // Check for specific error types
    if apiErr, ok := err.(*myapi.APIError); ok {
        switch apiErr.StatusCode {
        case 404:
            // Handle not found
        case 401, 403:
            // Handle auth errors
        default:
            log.Printf("API error %d: %s", apiErr.StatusCode, apiErr.Error())
        }
    }
}

// Helper functions
if myapi.IsNotFound(err) {
    // Handle 404
}
if myapi.IsUnauthorized(err) {
    // Handle 401
}
```

### Working with Responses

```go
resp, err := client.ListItems(ctx)
if err != nil {
    log.Fatal(err)
}
defer resp.Body.Close()

// Check status code
if resp.StatusCode == http.StatusOK {
    // Read JSON response
    var items []Item
    if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
        log.Fatal(err)
    }
}
```

## Complete Example

See the [examples/](examples/) directory for a complete working example.

```bash
# Generate the pet store client
gooc-gen generate --file examples/petstore.yaml --output ./generated --package petstore

# The generated client is ready to use!
cd generated && go build .
```

## Troubleshooting

### "failed to parse spec"

Check your YAML syntax and required fields:
- `collection.name` is required
- Each request needs `id`, `name`, `method`, `url`

### Generated code won't compile

Run with `-v` for verbose errors:
```bash
gooc-gen generate --file spec.yaml --output ./out -v
```

### "reserved keyword" errors

Keywords like `type` are automatically escaped to `type_` in parameter names.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup and contribution guidelines.
