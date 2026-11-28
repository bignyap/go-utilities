// Package factory provides factory functions for creating crypto services
package crypto

import (
	"fmt"
	"sync"




)

var (
	globalService     EncryptionService
	globalServiceOnce sync.Once
)

// NewKMSProvider creates a new KMS provider based on configuration
func NewKMSProvider(providerType KMSProviderType) (KMSProvider, error) {
	switch providerType {
	case KMSProviderLocal:
		cfg := LoadLocalConfig()
		return NewLocalKMSProvider(cfg)

	case KMSProviderVault:
		cfg := LoadVaultConfig()
		return NewVaultKMSProvider(cfg)

	case KMSProviderAWS:
		return nil, fmt.Errorf("AWS KMS provider not yet implemented")

	default:
		return nil, fmt.Errorf("unknown KMS provider type: %s", providerType)
	}
}

// NewKMSProviderWithConfig creates a new KMS provider with explicit configuration
func NewKMSProviderWithConfig(providerType KMSProviderType, cfg interface{}) (KMSProvider, error) {
	switch providerType {
	case KMSProviderLocal:
		localCfg, ok := cfg.(LocalConfig)
		if !ok {
			return nil, fmt.Errorf("invalid config type for local provider")
		}
		return NewLocalKMSProvider(localCfg)

	case KMSProviderVault:
		vaultCfg, ok := cfg.(VaultConfig)
		if !ok {
			return nil, fmt.Errorf("invalid config type for vault provider")
		}
		return NewVaultKMSProvider(vaultCfg)

	case KMSProviderAWS:
		return nil, fmt.Errorf("AWS KMS provider not yet implemented")

	default:
		return nil, fmt.Errorf("unknown KMS provider type: %s", providerType)
	}
}

// NewEncryptionService creates a new encryption service with the default configuration
func NewEncryptionService() (EncryptionService, error) {
	cfg := LoadCryptoConfig()
	return NewEncryptionServiceWithProvider(cfg.Provider)
}

// NewEncryptionServiceWithProvider creates a new encryption service with the specified provider
func NewEncryptionServiceWithProvider(providerType KMSProviderType) (EncryptionService, error) {
	provider, err := NewKMSProvider(providerType)
	if err != nil {
		return nil, fmt.Errorf("failed to create KMS provider: %w", err)
	}
	return NewService(provider), nil
}

// NewEncryptionServiceWithConfig creates a new encryption service with explicit configuration
func NewEncryptionServiceWithConfig(providerType KMSProviderType, cfg interface{}) (EncryptionService, error) {
	provider, err := NewKMSProviderWithConfig(providerType, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create KMS provider: %w", err)
	}
	return NewService(provider), nil
}

// GetGlobalService returns the global encryption service, creating it if needed
func GetGlobalService() EncryptionService {
	globalServiceOnce.Do(func() {
		service, err := NewEncryptionService()
		if err != nil {
			// Fallback to local provider
			fmt.Printf("Failed to create global encryption service: %v, falling back to local\n", err)
			localProvider, _ := NewLocalKMSProvider(LocalConfig{
				KeyName: "kgb-fallback-kek",
			})
			service = NewService(localProvider)
		}
		globalService = service
	})
	return globalService
}

// SetGlobalService replaces the global encryption service with the provided instance
func SetGlobalService(service EncryptionService) {
	if service != nil {
		globalService = service
	}
}

// Reset resets the global service to nil, forcing recreation on next call
func Reset() {
	globalService = nil
	globalServiceOnce = sync.Once{}
}

