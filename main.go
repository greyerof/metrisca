package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/api"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
)

// Config holds the application configuration
type Config struct {
	PrometheusURL string
	Query         string
	Timeout       time.Duration
	BearerToken   string
	InsecureTLS   bool
}

// MetricsClient wraps the Prometheus client with application-specific methods
type MetricsClient struct {
	client v1.API
	config *Config
}

// BearerTokenRoundTripper adds bearer token authentication to HTTP requests
type BearerTokenRoundTripper struct {
	rt    http.RoundTripper
	token string
}

// RoundTrip implements the RoundTripper interface
func (b *BearerTokenRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if b.token != "" {
		req.Header.Set("Authorization", "Bearer "+b.token)
	}
	return b.rt.RoundTrip(req)
}

// NewMetricsClient creates a new MetricsClient instance
func NewMetricsClient(config *Config) (*MetricsClient, error) {
	clientConfig := api.Config{
		Address: config.PrometheusURL,
	}

	// Create base transport with optional TLS configuration
	baseTransport := http.DefaultTransport.(*http.Transport).Clone()

	// Configure TLS if insecure flag is set
	if config.InsecureTLS {
		baseTransport.TLSClientConfig = &tls.Config{
			InsecureSkipVerify: true,
		}
	}

	// Add bearer token authentication if provided
	if config.BearerToken != "" {
		clientConfig.RoundTripper = &BearerTokenRoundTripper{
			rt:    baseTransport,
			token: config.BearerToken,
		}
	} else {
		// Use the transport directly if no bearer token is needed
		clientConfig.RoundTripper = baseTransport
	}

	client, err := api.NewClient(clientConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create Prometheus client: %w", err)
	}

	return &MetricsClient{
		client: v1.NewAPI(client),
		config: config,
	}, nil
}

// ExecuteQuery executes a PromQL query and returns the results
func (mc *MetricsClient) ExecuteQuery(ctx context.Context, query string) (model.Value, error) {
	result, warnings, err := mc.client.Query(ctx, query, time.Now())
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	if len(warnings) > 0 {
		for _, warning := range warnings {
			fmt.Fprintf(os.Stderr, "Warning: %s\n", warning)
		}
	}

	return result, nil
}

// FormatOutput formats the query result for display
func FormatOutput(result model.Value) string {
	switch v := result.(type) {
	case model.Vector:
		if len(v) == 0 {
			return "No data found"
		}
		output := ""
		for _, sample := range v {
			output += fmt.Sprintf("%s => %v\n", sample.Metric, sample.Value)
		}
		return output
	case model.Matrix:
		if len(v) == 0 {
			return "No data found"
		}
		output := ""
		for _, sampleStream := range v {
			output += fmt.Sprintf("Metric: %s\n", sampleStream.Metric)
			for _, value := range sampleStream.Values {
				output += fmt.Sprintf("  %v => %v\n", value.Timestamp.Time(), value.Value)
			}
			output += "\n"
		}
		return output
	case *model.Scalar:
		return fmt.Sprintf("Scalar: %v\n", v.Value)
	case *model.String:
		return fmt.Sprintf("String: %s\n", v.Value)
	default:
		return fmt.Sprintf("Unknown result type: %T\n", result)
	}
}

// parseFlags parses command line flags and returns the configuration
func parseFlags() (*Config, error) {
	var (
		prometheusURL = flag.String("prometheus-url", "", "Prometheus server URL (required)")
		query         = flag.String("query", "", "PromQL query to execute (required)")
		timeout       = flag.Duration("timeout", 30*time.Second, "Query timeout duration")
		bearerToken   = flag.String("bearer-token", "", "Bearer token for authentication (optional)")
		insecureTLS   = flag.Bool("insecure-tls", false, "Skip TLS certificate verification (insecure)")
		help          = flag.Bool("help", false, "Show help message")
	)

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "metrisca - A command-line tool for executing Prometheus queries\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s -prometheus-url http://localhost:9090 -query 'up'\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -prometheus-url http://localhost:9090 -query 'rate(http_requests_total[5m])' -timeout 10s\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -prometheus-url https://prometheus.example.com -bearer-token 'your-token-here' -query 'up'\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -prometheus-url https://self-signed.example.com -insecure-tls -query 'up'\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -prometheus-url https://secured.example.com -bearer-token 'token' -insecure-tls -query 'up'\n", os.Args[0])
	}

	flag.Parse()

	if *help {
		flag.Usage()
		os.Exit(0)
	}

	if *prometheusURL == "" {
		return nil, fmt.Errorf("prometheus-url is required")
	}

	if *query == "" {
		return nil, fmt.Errorf("query is required")
	}

	return &Config{
		PrometheusURL: *prometheusURL,
		Query:         *query,
		Timeout:       *timeout,
		BearerToken:   *bearerToken,
		InsecureTLS:   *insecureTLS,
	}, nil
}

func main() {
	config, err := parseFlags()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		flag.Usage()
		os.Exit(1)
	}

	client, err := NewMetricsClient(config)
	if err != nil {
		log.Fatalf("Failed to create metrics client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
	defer cancel()

	result, err := client.ExecuteQuery(ctx, config.Query)
	if err != nil {
		log.Fatalf("Failed to execute query: %v", err)
	}

	jsonString, err := json.Marshal(result)
	if err != nil {
		log.Fatalf("Failed to marshal result: %v", err)
	}
	fmt.Println(string(jsonString))

	// output := FormatOutput(result)
	// fmt.Print(output)
}
