package otel

import (
	"context"
	"fmt"
	"sync"


)

var (
	globalProvider     Provider
	globalProviderOnce sync.Once
	globalProviderMu   sync.RWMutex
)

// NewProvider creates a new OpenTelemetry provider based on configuration
func NewProvider(cfg OtelConfig) (Provider, error) {
	return NewOtelProvider(cfg)
}

// GetGlobalProvider returns the global provider instance, creating it if needed
func GetGlobalProvider() Provider {
	globalProviderOnce.Do(func() {
		provider, err := NewProvider(DefaultConfig())
		if err != nil {
			// We can't use a logger to log provider creation failure
			// so we'll use fmt as a fallback
			fmt.Printf("Failed to create global OpenTelemetry provider: %v\n", err)
			// Return a no-op provider as fallback
			provider, _ = NewProvider(OtelConfig{
				EnableTraces:  false,
				EnableMetrics: false,
			})
		}
		globalProviderMu.Lock()
		globalProvider = provider
		globalProviderMu.Unlock()
	})

	globalProviderMu.RLock()
	defer globalProviderMu.RUnlock()
	return globalProvider
}

// SetGlobalProvider replaces the global provider with the provided instance
func SetGlobalProvider(provider Provider) {
	if provider != nil {
		globalProviderMu.Lock()
		globalProvider = provider
		globalProviderMu.Unlock()
	}
}

// Shutdown gracefully shuts down the global provider
func Shutdown(ctx context.Context) error {
	globalProviderMu.RLock()
	provider := globalProvider
	globalProviderMu.RUnlock()

	if provider != nil {
		return provider.Shutdown(ctx)
	}
	return nil
}

// Reset resets the global provider to nil, forcing recreation on next call
func Reset() {
	globalProviderMu.Lock()
	globalProvider = nil
	globalProviderMu.Unlock()
	globalProviderOnce = sync.Once{}
}
