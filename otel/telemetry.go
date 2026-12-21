package otel

import (
	"context"
	"fmt"
	"strconv"

	"strings"
)

// TelemetryConfig holds telemetry configuration options
type TelemetryConfig struct {
	// ServiceName is the name of the service for telemetry identification
	ServiceName string
	// DefaultEnabled determines if telemetry is enabled by default when env vars are not set
	DefaultEnabled bool
}

// InitializeTelemetryFromEnv creates a telemetry provider from environment variables.
// It reads the following environment variables:
//   - OTEL_ENABLE_TRACES: Enable distributed tracing (default: false or TelemetryConfig.DefaultEnabled)
//   - OTEL_ENABLE_METRICS: Enable metrics collection (default: false or TelemetryConfig.DefaultEnabled)
//   - OTEL_EXPORTER_TYPE: Exporter type - "otlp", "elastic-apm", or "console" (default: "elastic-apm")
//   - OTEL_EXPORTER_OTLP_ENDPOINT: OTLP gRPC endpoint (default: "localhost:4317")
//   - OTEL_EXPORTER_OTLP_INSECURE: Disable TLS for OTLP gRPC (default: false)
//   - OTEL_EXPORTER_OTLP_HEADERS: Comma-separated key=value headers for OTLP (e.g. "Authorization=Basic ...")
//   - OTEL_SERVICE_NAME: Service name for telemetry (default: TelemetryConfig.ServiceName)
//   - OTEL_SERVICE_VERSION: Service version (default: "1.0.0")
//   - OTEL_SERVICE_ENVIRONMENT: Environment name (default: "dev")
//   - OTEL_SAMPLING_TYPE: Sampling type - "traceid" or "always" (default: "traceid")
//   - OTEL_SAMPLING_TYPE: Sampling type - "traceid-ratio", "always-on", or "always-off" (default: "traceid-ratio")
//   - OTEL_SAMPLING_RATIO: Sampling ratio 0.0-1.0 (default: 1.0)
//   - ELASTIC_APM_SERVER_URL: Elastic APM server URL (default: "http://apm-server:8200")
//   - ELASTIC_APM_SECRET_TOKEN: Elastic APM secret token (default: "")
//   - ELASTIC_APM_API_KEY: Elastic APM API key (default: "")
//
// Returns nil provider if both traces and metrics are disabled.
func InitializeTelemetryFromEnv(cfg TelemetryConfig) (Provider, error) {
	defaultEnabled := boolToString(cfg.DefaultEnabled)

	enableTraces, _ := strconv.ParseBool(getEnv("OTEL_ENABLE_TRACES", defaultEnabled))
	enableMetrics, _ := strconv.ParseBool(getEnv("OTEL_ENABLE_METRICS", defaultEnabled))

	if !enableTraces && !enableMetrics {
		// Telemetry is disabled
		return nil, nil
	}

	// Build OpenTelemetry configuration
	otelCfg := OtelConfig{
		EnableTraces:  enableTraces,
		EnableMetrics: enableMetrics,
		Resource: ResourceConfig{
			ServiceName:        getEnv("OTEL_SERVICE_NAME", cfg.ServiceName),
			ServiceVersion:     getEnv("OTEL_SERVICE_VERSION", "1.0.0"),
			ServiceEnvironment: getEnv("OTEL_SERVICE_ENVIRONMENT", getEnv("ENVIRONMENT", "dev")),
		},
	}

	exporterCfg, err := buildExporterConfigFromEnv()
	if err != nil {
		return nil, err
	}

	// Configure trace exporter if traces are enabled
	if enableTraces {
		samplingRatio, _ := strconv.ParseFloat(getEnv("OTEL_SAMPLING_RATIO", "1.0"), 64)
		otelCfg.Sampling = SamplingConfig{
			Type:  SamplingType(getEnv("OTEL_SAMPLING_TYPE", string(SamplingTypeTraceID))),
			Ratio: samplingRatio,
		}
		otelCfg.TraceExporter = exporterCfg
	}

	// Configure metric exporter if metrics are enabled
	if enableMetrics {
		otelCfg.MetricExporter = exporterCfg
	}

	// Create the OpenTelemetry provider
	provider, err := NewProvider(otelCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create telemetry provider: %w", err)
	}

	return provider, nil
}

func buildExporterConfigFromEnv() (ExporterConfig, error) {
	exporterType := ExporterType(strings.ToLower(getEnv("OTEL_EXPORTER_TYPE", string(ExporterTypeElasticAPM))))

	switch exporterType {
	case ExporterTypeOTLP:
		insecure, _ := strconv.ParseBool(getEnv("OTEL_EXPORTER_OTLP_INSECURE", "false"))
		return ExporterConfig{
			Type:     ExporterTypeOTLP,
			Endpoint: getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317"),
			Insecure: insecure,
			Headers:  parseOTLPHeaders(getEnv("OTEL_EXPORTER_OTLP_HEADERS", "")),
		}, nil

	case ExporterTypeConsole:
		return ExporterConfig{
			Type: ExporterTypeConsole,
		}, nil

	case ExporterTypeElasticAPM:
		return ExporterConfig{
			Type:     ExporterTypeElasticAPM,
			Insecure: true, // APM server is typically in the same Docker network
			ElasticAPM: ElasticAPMConfig{
				ServerURL:   getEnv("ELASTIC_APM_SERVER_URL", "http://apm-server:8200"),
				SecretToken: getEnv("ELASTIC_APM_SECRET_TOKEN", ""),
				APIKey:      getEnv("ELASTIC_APM_API_KEY", ""),
			},
		}, nil

	default:
		return ExporterConfig{}, fmt.Errorf("unsupported OTEL_EXPORTER_TYPE: %q (expected otlp, elastic-apm, or console)", exporterType)
	}
}

func parseOTLPHeaders(raw string) map[string]string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	headers := make(map[string]string)
	for _, pair := range strings.Split(raw, ",") {
		k, v, ok := strings.Cut(pair, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if k != "" {
			headers[k] = v
		}
	}
	if len(headers) == 0 {
		return nil
	}
	return headers
}

// ShutdownTelemetry gracefully shuts down the telemetry provider.
// It's safe to call with a nil provider.
func ShutdownTelemetry(provider Provider) error {
	if provider == nil {
		return nil
	}

	ctx := context.Background()
	if err := provider.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to shutdown telemetry provider: %w", err)
	}

	return nil
}

func boolToString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
