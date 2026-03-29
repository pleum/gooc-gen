# Examples

This directory contains example OpenCollection YAML specifications and generated clients.

## Pet Store API (`petstore.yaml`)

A complete example demonstrating all gooc-gen features:

### Features Demonstrated

- **HTTP Methods**: GET, POST, PUT, DELETE
- **Path Parameters**: `/pets/{{petId}}`
- **Query Parameters**: `?limit=10&offset=0`
- **Authentication Types**:
  - Bearer token (JWT)
  - Basic auth (username/password)
  - API Key (header or query)
- **Request Headers**: Accept, Content-Type
- **Pagination**: limit/offset query params

### Generate the Client

```bash
# From the project root
go run ./cmd/gooc-gen generate --file examples/petstore.yaml --output ./generated --package petstore
```

This generates:
- `generated/client.go` - HTTP client with methods for each endpoint
- `generated/types.go` - Go structs for request/response bodies (when schemas are defined)

### Using the Generated Client

```go
package main

import (
    "context"
    "log"
    "strings"
    
    "github.com/example/myproject/generated"
)

func main() {
    // Create client with options
    client := petstore.NewClient(
        petstore.WithBaseURL("https://api.petstore.com"),
        petstore.WithBearerToken("my-api-token"),
    )
    
    // List pets with pagination
    resp, err := client.ListAllPets(context.Background(), 10, 0)
    if err != nil {
        log.Fatal(err)
    }
    defer resp.Body.Close()
    
    // Handle response
    // ... read resp.Body ...
    
    // Get a specific pet by ID
    resp, err = client.GetAPetById(context.Background(), "123")
    if err != nil {
        if petstore.IsNotFound(err) {
            log.Println("Pet not found")
        } else {
            log.Fatal(err)
        }
    }
    defer resp.Body.Close()
    
    // Create a new pet (requires bearer auth)
    body := strings.NewReader(`{"name": "Fluffy", "species": "cat"}`)
    resp, err = client.CreateANewPet(context.Background(), body)
    if err != nil {
        log.Fatal(err)
    }
    defer resp.Body.Close()
    
    log.Printf("Created pet, status: %s", resp.Status)
}
```

### Error Handling

The generated client provides typed errors:

```go
resp, err := client.GetAPetById(context.Background(), "999")
if err != nil {
    if apiErr, ok := err.(*petstore.APIError); ok {
        switch apiErr.StatusCode {
        case 404:
            log.Println("Pet not found")
        case 401:
            log.Println("Authentication required")
        case 403:
            log.Println("Permission denied")
        default:
            log.Printf("API error: %s", apiErr.Error())
        }
    }
}
```

### Authentication Methods

```go
// Bearer token
client := petstore.NewClient(
    petstore.WithBearerToken("eyJhbGciOiJIUzI1NiIs..."),
)

// Basic auth
client := petstore.NewClient(
    petstore.WithBasicAuth("username", "password"),
)

// API Key in header
client := petstore.NewClient(
    petstore.WithAPIKeyInHeader("X-API-Key", "secret-key"),
)

// API Key in query string
client := petstore.NewClient(
    petstore.WithAPIKeyInQuery("api_key", "secret-key"),
)
```

### Using Generated Types

When you define `requestBody` or `response` schemas in your spec, gooc-gen creates Go structs:

```go
// Create a request using the generated type
reqBody := petstore.CreateANewPetRequest{
    Name:    "Fluffy",
    Species: "cat",
    Age:     3,
    Tags:    []string{"friendly", "indoor"},
}

// Marshal to JSON
jsonBody, _ := json.Marshal(reqBody)
resp, err := client.CreateANewPet(
    context.Background(),
    strings.NewReader(string(jsonBody)),
)

// Decode response into generated type
var pet petstore.GetAPetByIdResponse
if err := json.NewDecoder(resp.Body).Decode(&pet); err != nil {
    log.Fatal(err)
}
fmt.Printf("Pet: %s (age %d)\n", pet.Name, pet.Age)
```

## Writing Your Own Spec

See [OpenCollection Specification](https://spec.opencollection.com) for the full YAML format.

Minimal example:

```yaml
version: "1.0"
collection:
  name: My API
  
requests:
  - id: get-user
    name: Get User
    method: GET
    url: "{{baseUrl}}/users/{{userId}}"
```
