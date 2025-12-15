// Package driver implements the COSI driver interfaces for Garage.
package driver

import (
	"context"

	"k8s.io/klog/v2"
	cosi "sigs.k8s.io/container-object-storage-interface-spec"
)

// identityServer implements the COSI IdentityServer interface.
type identityServer struct {
	cosi.UnimplementedIdentityServer
	driverName string
}

// NewIdentityServer creates a new IdentityServer.
func NewIdentityServer(driverName string) cosi.IdentityServer {
	return &identityServer{
		driverName: driverName,
	}
}

// DriverGetInfo returns the driver's identity information.
func (s *identityServer) DriverGetInfo(ctx context.Context, req *cosi.DriverGetInfoRequest) (*cosi.DriverGetInfoResponse, error) {
	klog.V(4).InfoS("DriverGetInfo called", "driverName", s.driverName)

	return &cosi.DriverGetInfoResponse{
		Name: s.driverName,
	}, nil
}
