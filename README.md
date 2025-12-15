# Garage COSI Driver

A [Container Object Storage Interface (COSI)](https://kubernetes.io/blog/2022/09/02/cosi-kubernetes-object-storage-management/) driver for [Garage](https://garagehq.deuxfleurs.fr/), enabling Kubernetes-native bucket provisioning and access management.

## Overview

This driver implements the COSI specification to integrate Garage object storage with Kubernetes. It allows you to:

- Provision buckets using `BucketClaim` resources
- Manage bucket access using `BucketAccess` resources
- Automatically create and manage S3 credentials

## Prerequisites

- Kubernetes cluster v1.25+ with COSI CRDs installed
- Garage cluster with Admin API enabled
- Admin API token with bucket and key management permissions

### Installing COSI CRDs

```bash
# Install COSI controller and CRDs
kubectl apply -k github.com/kubernetes-sigs/container-object-storage-interface-api
kubectl apply -k github.com/kubernetes-sigs/container-object-storage-interface-controller
```

## Installation

### 1. Configure Garage Connection

Edit `deploy/secret.yaml` with your Garage configuration:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: garage-cosi-config
  namespace: garage-cosi-system
type: Opaque
stringData:
  GARAGE_ENDPOINT: "http://garage-admin.garage.svc:3903"
  GARAGE_ADMIN_TOKEN: "your-admin-token-here"
  GARAGE_S3_ENDPOINT: "http://garage-s3.garage.svc:3900"
  GARAGE_S3_REGION: "garage"
```

### 2. Deploy the Driver

```bash
# Using kustomize
kubectl apply -k deploy/

# Or using make
make deploy
```

### 3. Create BucketClass and BucketAccessClass

```bash
kubectl apply -f deploy/examples/bucketclass.yaml
kubectl apply -f deploy/examples/bucketaccessclass.yaml
```

## Usage

### Creating a Bucket

Create a `BucketClaim` to provision a new bucket:

```yaml
apiVersion: objectstorage.k8s.io/v1alpha1
kind: BucketClaim
metadata:
  name: my-bucket
  namespace: default
spec:
  bucketClassName: garage-bucket-class
  protocols:
    - s3
```

### Accessing the Bucket

Create a `BucketAccess` to get credentials for the bucket:

```yaml
apiVersion: objectstorage.k8s.io/v1alpha1
kind: BucketAccess
metadata:
  name: my-bucket-access
  namespace: default
spec:
  bucketClaimName: my-bucket
  bucketAccessClassName: garage-bucket-access-class
  credentialsSecretName: my-bucket-credentials
```

The driver will create a Secret named `my-bucket-credentials` containing:

- `accessKeyID` - S3 access key
- `accessSecretKey` - S3 secret key
- `endpoint` - S3 endpoint URL
- `region` - S3 region name

### Using Credentials in a Pod

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: my-app
spec:
  containers:
    - name: app
      image: my-app:latest
      env:
        - name: AWS_ACCESS_KEY_ID
          valueFrom:
            secretKeyRef:
              name: my-bucket-credentials
              key: accessKeyID
        - name: AWS_SECRET_ACCESS_KEY
          valueFrom:
            secretKeyRef:
              name: my-bucket-credentials
              key: accessSecretKey
        - name: S3_ENDPOINT
          valueFrom:
            secretKeyRef:
              name: my-bucket-credentials
              key: endpoint
```

## Configuration

The driver is configured via environment variables:

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `GARAGE_ENDPOINT` | Yes | - | Garage Admin API URL |
| `GARAGE_ADMIN_TOKEN` | Yes | - | Admin API bearer token |
| `GARAGE_S3_ENDPOINT` | Yes | - | S3 endpoint for credentials |
| `GARAGE_S3_REGION` | No | `garage` | S3 region name |
| `COSI_ENDPOINT` | No | `unix:///var/lib/cosi/cosi.sock` | gRPC socket path |
| `DRIVER_NAME` | No | `garage.objectstorage.k8s.io` | Driver identity |

## Architecture

```
┌─────────────────────────────────────────────────┐
│              garage-cosi-driver Pod             │
│  ┌─────────────────┐   ┌─────────────────────┐  │
│  │ garage-cosi-    │   │ objectstorage-      │  │
│  │ driver          │◄─►│ provisioner-sidecar │  │
│  │                 │   │                     │  │
│  └────────┬────────┘   └─────────────────────┘  │
│           │ Unix Socket                         │
└───────────┼─────────────────────────────────────┘
            │ HTTP
            ▼
┌───────────────────────┐
│   Garage Cluster      │
│   Admin API :3903     │
│   S3 API :3900        │
└───────────────────────┘
```

The driver communicates with the COSI sidecar via a Unix socket. The sidecar handles Kubernetes resource watching and calls the driver's gRPC methods. The driver then translates these requests into Garage Admin API calls.

## Development

### Building

```bash
# Build binary
make build

# Build container image
make container

# Run tests
make test

# Format code
make fmt

# Run linter
make lint
```

### Testing Locally

```bash
# Set environment variables
export GARAGE_ENDPOINT="http://localhost:3903"
export GARAGE_ADMIN_TOKEN="your-token"
export GARAGE_S3_ENDPOINT="http://localhost:3900"

# Run the driver
./bin/garage-cosi-driver -v=4
```

## COSI Operations

### DriverCreateBucket

Creates a bucket in Garage with the COSI-provided name as a global alias. If a bucket with the same alias exists, returns the existing bucket ID (idempotent).

### DriverDeleteBucket

Deletes a bucket by ID. Returns success if the bucket doesn't exist (idempotent).

### DriverGrantBucketAccess

Creates a new API key in Garage and grants it read/write permissions on the specified bucket. Returns the credentials in the response.

### DriverRevokeBucketAccess

Deletes the API key associated with the access grant. Returns success if the key doesn't exist (idempotent).

## License

Apache License 2.0

## References

- [COSI Specification](https://github.com/kubernetes-sigs/container-object-storage-interface-spec)
- [Garage Documentation](https://garagehq.deuxfleurs.fr/documentation/)
- [Garage Admin API](https://garagehq.deuxfleurs.fr/documentation/reference-manual/admin-api/)
