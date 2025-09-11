# metrisca

A command-line tool for executing Prometheus queries with clean, formatted output.

## Features

- Execute PromQL queries against any Prometheus server
- Clean, formatted output for different result types (vectors, matrices, scalars, strings)
- Configurable timeout for queries
- Comprehensive error handling and validation
- Built with Go best practices and clean architecture

## Installation

### Build from source

```bash
git clone <repository-url>
cd metrisca
go build -o metrisca .
```

## Usage

```bash
./metrisca -prometheus-url <PROMETHEUS_URL> -query <PROMQL_QUERY> [options]
```

### Required Flags

- `-prometheus-url`: Prometheus server URL (e.g., `http://localhost:9090`)
- `-query`: PromQL query to execute (e.g., `up`, `rate(http_requests_total[5m])`)

### Optional Flags

- `-bearer-token`: Bearer token for authentication (for secured Prometheus instances)
- `-insecure-tls`: Skip TLS certificate verification (useful for self-signed certificates)
- `-timeout`: Query timeout duration (default: 30s)
- `-help`: Show help message

### Examples

```bash
# Check which services are up
./metrisca -prometheus-url http://localhost:9090 -query 'up'

# Get HTTP request rate over 5 minutes
./metrisca -prometheus-url http://localhost:9090 -query 'rate(http_requests_total[5m])'

# Query with custom timeout
./metrisca -prometheus-url http://localhost:9090 -query 'up' -timeout 10s

# Query a remote Prometheus instance
./metrisca -prometheus-url https://prometheus.example.com -query 'node_cpu_seconds_total'

# Query with bearer token authentication
./metrisca -prometheus-url https://secured-prometheus.example.com -bearer-token 'your-bearer-token-here' -query 'up'

# Query with self-signed certificate (skip TLS verification)
./metrisca -prometheus-url https://self-signed-prometheus.local -insecure-tls -query 'up'

# Query with both bearer token and insecure TLS
./metrisca -prometheus-url https://internal-prometheus.company.com -bearer-token 'token123' -insecure-tls -query 'node_memory_usage'
```

## Output Format

The tool automatically formats output based on the query result type:

- **Vector**: Shows each metric with its value
- **Matrix**: Shows time series data with timestamps
- **Scalar**: Shows single numeric values
- **String**: Shows string values

## Architecture

The application follows Go best practices with:

- Clean separation of concerns
- Proper error handling with context
- Structured configuration management
- Type-safe Prometheus client integration
- Comprehensive CLI argument validation

## Dependencies

- `github.com/prometheus/client_golang` - Official Prometheus Go client
- `github.com/prometheus/common` - Common Prometheus utilities

## License

This project is open source and available under standard open source licenses.
