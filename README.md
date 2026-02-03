# OwlDB

A lightweight NoSQL document database written in Go, featuring RESTful API, real-time subscriptions, JSON Schema validation, and concurrent-safe data structures.

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![REST API](https://img.shields.io/badge/REST-API-green?style=for-the-badge)

## Features

- **RESTful API** - Full CRUD operations via HTTP (GET, PUT, POST, DELETE, PATCH)
- **Real-time Subscriptions** - Server-Sent Events (SSE) for live data updates
- **JSON Schema Validation** - Validate documents against custom schemas
- **Token-based Authentication** - Secure access with expiring tokens
- **Concurrent-safe Storage** - Thread-safe skip list implementation for high-performance reads/writes
- **JSON Patch Support** - Atomic updates with ArrayAdd, ArrayRemove, ObjectAdd operations
- **Document Metadata** - Automatic tracking of createdBy, createdAt, lastModifiedBy, lastModifiedAt

## Tech Stack

- **Language**: Go 1.21+
- **Data Structure**: Concurrent Skip List (lock-based)
- **Schema Validation**: [jsonschema](https://github.com/santhosh-tekuri/jsonschema)
- **Architecture**: Layered (HTTP Handlers → Database System → Documents)

## Getting Started

### Prerequisites

- Go 1.21 or higher

### Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/shivam-dalmia/owlDB.git
   cd owlDB
   ```

2. Install dependencies:
   ```bash
   go mod download
   ```

3. Build the server:
   ```bash
   go build -o owldb
   ```

### Running the Server

```bash
./owldb -s <schema-file> -t <tokens-file> -p <port>
```

**Flags:**
| Flag | Description | Required |
|------|-------------|----------|
| `-s` | Path to JSON schema file for document validation | Yes |
| `-t` | Path to JSON tokens file (user:token mapping) | No |
| `-p` | Port number to listen on (default: 3318) | No |

**Example:**
```bash
./owldb -s jsonSchema/schemas/schemaEmpty.json -t auth/toks.json -p 4318
```

### Token File Format

Create a JSON file mapping usernames to tokens:
```json
{
  "alice": "secret-token-123",
  "bob": "another-token-456"
}
```

### Schema File Format

Use standard JSON Schema to define document structure:
```json
{
  "type": "object",
  "properties": {
    "title": { "type": "string" },
    "content": { "type": "string" }
  },
  "required": ["title"]
}
```

Use an empty schema `{}` to accept any document structure.

## API Reference

### Authentication

```bash
# Login - Get a token
POST /auth
Body: { "username": "alice" }
Response: { "token": "generated-token" }

# Logout
DELETE /auth
Header: Authorization: Bearer <token>
```

### Database Operations

```bash
# Create database
PUT /v1/<database>
Header: Authorization: Bearer <token>

# List all databases
GET /v1/
Header: Authorization: Bearer <token>
```

### Collection & Document Operations

```bash
# Create/Update document
PUT /v1/<database>/<collection>/<document>
Header: Authorization: Bearer <token>
Body: { "your": "document" }

# Get document
GET /v1/<database>/<collection>/<document>
Header: Authorization: Bearer <token>

# Delete document
DELETE /v1/<database>/<collection>/<document>
Header: Authorization: Bearer <token>

# Subscribe to changes (SSE)
GET /v1/<database>/<collection>/?subscribe=true
Header: Authorization: Bearer <token>
```

### JSON Patch Operations

```bash
PATCH /v1/<database>/<collection>/<document>
Header: Authorization: Bearer <token>
Body: [
  { "op": "ObjectAdd", "path": "/field", "value": "new-value" },
  { "op": "ArrayAdd", "path": "/items", "value": "new-item" },
  { "op": "ArrayRemove", "path": "/items", "value": "item-to-remove" }
]
```

## Project Structure

```
├── main.go                    # Entry point, CLI flags, graceful shutdown
├── auth/                      # Authentication & token management
│   └── auth.go               # Token validation with expiration
├── httpHandlers/             # HTTP routing & request handling
│   ├── httpHandlers.go       # REST endpoint implementations
│   └── patchTypes.go         # JSON Patch operation types
├── owlDB/                    # Core database system
│   ├── owlDB.go              # Database & collection management
│   ├── pathFollower.go       # URL path navigation
│   ├── databaseSystemAccessor/  # Concurrent access wrapper
│   └── subscribeable_document/  # Document with SSE subscriptions
├── interfaces/               # Interface definitions
│   ├── concurrentList/       # Concurrent data structure interface
│   ├── document/             # Document interface
│   └── systemAccessor/       # System accessor interface
├── skiplist/                 # Thread-safe skip list implementation
│   └── skiplist.go           # Core concurrent data structure
├── jsonSchema/               # JSON schema validation
│   └── jsonSchema.go         # Schema compiler & validator
├── pathparsing/              # URL path parsing utilities
└── jsonvisit/                # JSON visitor pattern utilities
```

## Architecture

### Layered Design

```
┌─────────────────────────────────────┐
│         HTTP Handlers               │  ← REST API endpoints
├─────────────────────────────────────┤
│      Database System Accessor       │  ← Concurrent access control
├─────────────────────────────────────┤
│           OwlDB Core                │  ← Database/Collection logic
├─────────────────────────────────────┤
│    Subscribeable Documents          │  ← Documents with SSE support
├─────────────────────────────────────┤
│      Concurrent Skip List           │  ← Thread-safe storage
└─────────────────────────────────────┘
```

### Key Design Decisions

- **Skip List** for O(log n) operations with fine-grained locking
- **Interface-based design** for testability and flexibility
- **SSE subscriptions** at document and collection level
- **Automatic metadata** tracking for audit trails

## Running with M3ssag1n8 Frontend

OwlDB serves as the backend for the [M3ssag1n8](https://github.com/shivam-dalmia/M3ssag1n8-app) messaging application.

```bash
# Start OwlDB
./owldb -s jsonSchema/schemas/schemaEmpty.json -t auth/toks.json -p 4318

# Login to get a token
curl -X POST http://localhost:4318/auth \
  -H "Content-Type: application/json" \
  -d '{"username": "yourname"}'
# Response: {"token": "generated-token"}

# Create the messaging database
curl -X PUT http://localhost:4318/v1/m3ssag1n8 \
  -H "Authorization: Bearer <your-token>"

# Start M3ssag1n8 frontend (in another terminal)
cd ../M3ssag1n8-app
npm start
```

## Testing

```bash
go test ./...
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built as part of a software engineering course project
- Uses [santhosh-tekuri/jsonschema](https://github.com/santhosh-tekuri/jsonschema) for schema validation
