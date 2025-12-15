package driver

import (
	"context"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"k8s.io/klog/v2"

	"github.com/iolson/garage-cosi-driver/pkg/garage"
	cosi "sigs.k8s.io/container-object-storage-interface-spec"
)

// ProvisionerConfig holds configuration needed by the provisioner.
type ProvisionerConfig struct {
	S3Endpoint string
	S3Region   string
}

// provisionerServer implements the COSI ProvisionerServer interface.
type provisionerServer struct {
	cosi.UnimplementedProvisionerServer
	garageClient *garage.Client
	config       *ProvisionerConfig
}

// NewProvisionerServer creates a new ProvisionerServer.
func NewProvisionerServer(garageClient *garage.Client, cfg *ProvisionerConfig) cosi.ProvisionerServer {
	return &provisionerServer{
		garageClient: garageClient,
		config:       cfg,
	}
}

// DriverCreateBucket creates a new bucket in Garage.
// The bucket is created with the COSI-provided name as a global alias.
func (s *provisionerServer) DriverCreateBucket(ctx context.Context, req *cosi.DriverCreateBucketRequest) (*cosi.DriverCreateBucketResponse, error) {
	bucketName := req.GetName()
	klog.V(2).InfoS("DriverCreateBucket called", "name", bucketName)

	// Check if bucket with this alias already exists (idempotency)
	existingBucket, err := s.garageClient.GetBucketByGlobalAlias(ctx, bucketName)
	if err == nil && existingBucket != nil {
		klog.V(2).InfoS("Bucket already exists with alias", "name", bucketName, "id", existingBucket.ID)
		return &cosi.DriverCreateBucketResponse{
			BucketId: existingBucket.ID,
		}, nil
	}

	// Only proceed if the error was "not found"
	if err != nil && !garage.IsNotFoundError(err) {
		klog.ErrorS(err, "Failed to check for existing bucket", "name", bucketName)
		return nil, status.Errorf(codes.Internal, "failed to check for existing bucket: %v", err)
	}

	// Create new bucket with global alias
	bucket, err := s.garageClient.CreateBucket(ctx, &garage.CreateBucketRequest{
		GlobalAlias: &bucketName,
	})
	if err != nil {
		// Handle race condition: bucket was created between our check and create
		if garage.IsConflictError(err) {
			existingBucket, getErr := s.garageClient.GetBucketByGlobalAlias(ctx, bucketName)
			if getErr == nil && existingBucket != nil {
				klog.V(2).InfoS("Bucket created by concurrent request", "name", bucketName, "id", existingBucket.ID)
				return &cosi.DriverCreateBucketResponse{
					BucketId: existingBucket.ID,
				}, nil
			}
		}
		klog.ErrorS(err, "Failed to create bucket", "name", bucketName)
		return nil, status.Errorf(codes.Internal, "failed to create bucket: %v", err)
	}

	klog.V(2).InfoS("Bucket created successfully", "name", bucketName, "id", bucket.ID)
	return &cosi.DriverCreateBucketResponse{
		BucketId: bucket.ID,
	}, nil
}

// DriverDeleteBucket deletes a bucket from Garage.
func (s *provisionerServer) DriverDeleteBucket(ctx context.Context, req *cosi.DriverDeleteBucketRequest) (*cosi.DriverDeleteBucketResponse, error) {
	bucketID := req.GetBucketId()
	klog.V(2).InfoS("DriverDeleteBucket called", "bucketId", bucketID)

	err := s.garageClient.DeleteBucket(ctx, bucketID)
	if err != nil {
		// If bucket doesn't exist, consider deletion successful (idempotent)
		if garage.IsNotFoundError(err) {
			klog.V(2).InfoS("Bucket already deleted", "bucketId", bucketID)
			return &cosi.DriverDeleteBucketResponse{}, nil
		}
		klog.ErrorS(err, "Failed to delete bucket", "bucketId", bucketID)
		return nil, status.Errorf(codes.Internal, "failed to delete bucket: %v", err)
	}

	klog.V(2).InfoS("Bucket deleted successfully", "bucketId", bucketID)
	return &cosi.DriverDeleteBucketResponse{}, nil
}

// DriverGrantBucketAccess creates credentials for accessing a bucket.
// A new API key is created and granted read/write permissions on the bucket.
func (s *provisionerServer) DriverGrantBucketAccess(ctx context.Context, req *cosi.DriverGrantBucketAccessRequest) (*cosi.DriverGrantBucketAccessResponse, error) {
	bucketID := req.GetBucketId()
	accountName := req.GetName()
	klog.V(2).InfoS("DriverGrantBucketAccess called", "bucketId", bucketID, "accountName", accountName)

	// Generate a unique key name using the account name and bucket ID prefix
	keyName := fmt.Sprintf("cosi-%s-%s", accountName, bucketID[:8])

	// Create a new API key for this access grant
	key, err := s.garageClient.CreateKey(ctx, &garage.CreateKeyRequest{
		Name: keyName,
	})
	if err != nil {
		klog.ErrorS(err, "Failed to create key", "keyName", keyName)
		return nil, status.Errorf(codes.Internal, "failed to create key: %v", err)
	}

	klog.V(4).InfoS("Created API key", "keyName", keyName, "accessKeyId", key.AccessKeyID)

	// Grant read/write permissions to the bucket
	_, err = s.garageClient.AllowBucketKey(ctx, &garage.AllowBucketKeyRequest{
		BucketID:    bucketID,
		AccessKeyID: key.AccessKeyID,
		Permissions: garage.Permissions{
			Read:  true,
			Write: true,
			Owner: false,
		},
	})
	if err != nil {
		// Clean up: delete the key we just created
		klog.ErrorS(err, "Failed to grant bucket permissions, cleaning up key", "keyName", keyName, "accessKeyId", key.AccessKeyID)
		if deleteErr := s.garageClient.DeleteKey(ctx, key.AccessKeyID); deleteErr != nil {
			klog.ErrorS(deleteErr, "Failed to clean up key after permission grant failure", "accessKeyId", key.AccessKeyID)
		}
		return nil, status.Errorf(codes.Internal, "failed to grant bucket permissions: %v", err)
	}

	klog.V(2).InfoS("Bucket access granted successfully",
		"bucketId", bucketID,
		"accountName", accountName,
		"accessKeyId", key.AccessKeyID,
	)

	return &cosi.DriverGrantBucketAccessResponse{
		AccountId: key.AccessKeyID,
		Credentials: map[string]*cosi.CredentialDetails{
			"s3": {
				Secrets: map[string]string{
					"accessKeyID":     key.AccessKeyID,
					"accessSecretKey": key.SecretAccessKey,
					"endpoint":        s.config.S3Endpoint,
					"region":          s.config.S3Region,
				},
			},
		},
	}, nil
}

// DriverRevokeBucketAccess revokes access to a bucket by deleting the API key.
func (s *provisionerServer) DriverRevokeBucketAccess(ctx context.Context, req *cosi.DriverRevokeBucketAccessRequest) (*cosi.DriverRevokeBucketAccessResponse, error) {
	bucketID := req.GetBucketId()
	accountID := req.GetAccountId()
	klog.V(2).InfoS("DriverRevokeBucketAccess called", "bucketId", bucketID, "accountId", accountID)

	err := s.garageClient.DeleteKey(ctx, accountID)
	if err != nil {
		// If key doesn't exist, consider revocation successful (idempotent)
		if garage.IsNotFoundError(err) {
			klog.V(2).InfoS("Key already deleted", "accountId", accountID)
			return &cosi.DriverRevokeBucketAccessResponse{}, nil
		}
		klog.ErrorS(err, "Failed to revoke bucket access", "bucketId", bucketID, "accountId", accountID)
		return nil, status.Errorf(codes.Internal, "failed to revoke bucket access: %v", err)
	}

	klog.V(2).InfoS("Bucket access revoked successfully", "bucketId", bucketID, "accountId", accountID)
	return &cosi.DriverRevokeBucketAccessResponse{}, nil
}
