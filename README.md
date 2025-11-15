# Go API Server

A basic REST API built with Go's native `net/http` package that compares JSON vs TOON format performance.

## Features

- RESTful endpoints for JSON and TOON format comparison
- JSON request/response handling
- Performance measurement client
- Error handling

## Endpoints

- `GET /api/getJSON` - Returns data in JSON format
- `GET /api/getTOON` - Returns data in TOON format

## Running the Server

```bash
go run main.go
```

The server will start on `http://localhost:8080`

## Running the Performance Client

In a separate terminal (while the server is running), execute the client to measure and compare the performance of both endpoints:

```bash
go run client/client.go
```

The client will:
- Fetch both endpoints
- Measure response times
- Compare performance
- Display data size differences

## Example Requests

### Get JSON data
```bash
curl http://localhost:8080/api/getJSON
```

### Get TOON data
```bash
curl http://localhost:8080/api/getTOON
```

## Project Structure

```
.
├── main.go          # Main server application
├── go.mod           # Go module file
├── client/
│   └── client.go    # Performance testing client
└── README.md        # This file
```

