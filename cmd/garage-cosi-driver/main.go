// Package main is the entry point for the Garage COSI driver.
package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"

	"k8s.io/klog/v2"
	"sigs.k8s.io/container-object-storage-interface-provisioner-sidecar/pkg/provisioner"

	"github.com/iolson/garage-cosi-driver/internal/config"
	"github.com/iolson/garage-cosi-driver/pkg/driver"
	"github.com/iolson/garage-cosi-driver/pkg/garage"
)

var version = "dev"

func main() {
	klog.InitFlags(nil)
	flag.Parse()

	klog.InfoS("Starting Garage COSI driver", "version", version)

	// Load configuration from environment variables
	cfg, err := config.Load()
	if err != nil {
		klog.ErrorS(err, "Failed to load configuration")
		os.Exit(1)
	}

	klog.V(2).InfoS("Configuration loaded",
		"garageEndpoint", cfg.GarageEndpoint,
		"s3Endpoint", cfg.S3Endpoint,
		"s3Region", cfg.S3Region,
		"cosiEndpoint", cfg.COSIEndpoint,
		"driverName", cfg.DriverName,
	)

	// Create Garage API client
	garageClient := garage.NewClient(cfg.GarageEndpoint, cfg.GarageAdminToken)

	// Create Identity and Provisioner servers
	identityServer := driver.NewIdentityServer(cfg.DriverName)
	provisionerServer := driver.NewProvisionerServer(garageClient, &driver.ProvisionerConfig{
		S3Endpoint: cfg.S3Endpoint,
		S3Region:   cfg.S3Region,
	})

	// Create COSI provisioner server
	server, err := provisioner.NewDefaultCOSIProvisionerServer(
		cfg.COSIEndpoint,
		identityServer,
		provisionerServer,
	)
	if err != nil {
		klog.ErrorS(err, "Failed to create COSI provisioner server")
		os.Exit(1)
	}

	// Set up signal handling for graceful shutdown
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	klog.InfoS("COSI provisioner server starting", "endpoint", cfg.COSIEndpoint)

	// Run the server
	if err := server.Run(ctx); err != nil {
		klog.ErrorS(err, "COSI provisioner server error")
		os.Exit(1)
	}

	klog.InfoS("Garage COSI driver stopped")
}
