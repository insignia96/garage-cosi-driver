// Package config handles configuration loading from environment variables.
package config

import (
	"errors"
	"os"
)

const (
	// Default values
	DefaultCOSIEndpoint = "unix:///var/lib/cosi/cosi.sock"
	DefaultDriverName   = "garage.objectstorage.k8s.io"
	DefaultS3Region     = "garage"
)

// Config holds the driver configuration.
type Config struct {
	// GarageEndpoint is the URL of the Garage Admin API (e.g., http://garage:3903).
	GarageEndpoint string

	// GarageAdminToken is the Bearer token for authenticating with the Admin API.
	GarageAdminToken string

	// S3Endpoint is the URL of the Garage S3 API to return in credentials.
	S3Endpoint string

	// S3Region is the S3 region name to return in credentials.
	S3Region string

	// COSIEndpoint is the Unix socket path for the COSI gRPC server.
	COSIEndpoint string

	// DriverName is the name to report in DriverGetInfo responses.
	DriverName string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		GarageEndpoint:   os.Getenv("GARAGE_ENDPOINT"),
		GarageAdminToken: os.Getenv("GARAGE_ADMIN_TOKEN"),
		S3Endpoint:       os.Getenv("GARAGE_S3_ENDPOINT"),
		S3Region:         os.Getenv("GARAGE_S3_REGION"),
		COSIEndpoint:     os.Getenv("COSI_ENDPOINT"),
		DriverName:       os.Getenv("DRIVER_NAME"),
	}

	// Apply defaults
	if cfg.S3Region == "" {
		cfg.S3Region = DefaultS3Region
	}
	if cfg.COSIEndpoint == "" {
		cfg.COSIEndpoint = DefaultCOSIEndpoint
	}
	if cfg.DriverName == "" {
		cfg.DriverName = DefaultDriverName
	}

	// Validate required fields
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Validate checks that all required configuration values are set.
func (c *Config) Validate() error {
	if c.GarageEndpoint == "" {
		return errors.New("GARAGE_ENDPOINT is required")
	}
	if c.GarageAdminToken == "" {
		return errors.New("GARAGE_ADMIN_TOKEN is required")
	}
	if c.S3Endpoint == "" {
		return errors.New("GARAGE_S3_ENDPOINT is required")
	}
	return nil
}
