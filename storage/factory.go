package storage

import (
	"fmt"



)

// NewStorageService creates a storage service based on the STORAGE_TYPE environment variable
// Supported types: "minio" (default), "s3"
func NewStorageService() (StorageService, error) {
	storageType := GetStorageType()
	return NewStorageServiceWithType(storageType)
}

// NewStorageServiceWithType creates a storage service of a specific type
// Useful for testing or when you need to explicitly specify the type
func NewStorageServiceWithType(storageType StorageType) (StorageService, error) {
	switch storageType {
	case StorageTypeMinio:
		cfg := LoadMinIOConfig()
		svc, err := NewMinIOStorageService(cfg)
		if err != nil {
			return nil, err
		}
		return svc, nil

	case StorageTypeS3:
		cfg := LoadS3Config()
		svc, err := NewS3StorageService(cfg)
		if err != nil {
			return nil, err
		}
		return svc, nil

	default:
		return nil, fmt.Errorf("unsupported storage type: %s (supported: minio, s3)", storageType)
	}
}

