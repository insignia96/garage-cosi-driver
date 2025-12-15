// Package garage provides a client for the Garage Admin API v2.
package garage

// CreateBucketRequest represents a request to create a new bucket.
type CreateBucketRequest struct {
	GlobalAlias *string     `json:"globalAlias,omitempty"`
	LocalAlias  *LocalAlias `json:"localAlias,omitempty"`
}

// LocalAlias represents a local alias configuration for a bucket.
type LocalAlias struct {
	AccessKeyID string      `json:"accessKeyId"`
	Alias       string      `json:"alias"`
	Allow       Permissions `json:"allow,omitempty"`
}

// Permissions represents read/write/owner permissions.
type Permissions struct {
	Read  bool `json:"read"`
	Write bool `json:"write"`
	Owner bool `json:"owner"`
}

// BucketInfo represents detailed information about a bucket.
type BucketInfo struct {
	ID            string          `json:"id"`
	GlobalAliases []string        `json:"globalAliases"`
	WebsiteAccess bool            `json:"websiteAccess"`
	WebsiteConfig *WebsiteConfig  `json:"websiteConfig,omitempty"`
	Keys          []BucketKeyInfo `json:"keys"`
	Objects       int64           `json:"objects"`
	Bytes         int64           `json:"bytes"`
	UnfinishedUploads       int64    `json:"unfinishedUploads"`
	UnfinishedMultipartUploads int64 `json:"unfinishedMultipartUploadBytes"`
	Quotas        *BucketQuotas   `json:"quotas,omitempty"`
}

// WebsiteConfig represents static website hosting configuration.
type WebsiteConfig struct {
	IndexDocument string `json:"indexDocument"`
	ErrorDocument string `json:"errorDocument"`
}

// BucketQuotas represents quota limits for a bucket.
type BucketQuotas struct {
	MaxSize    *int64 `json:"maxSize,omitempty"`
	MaxObjects *int64 `json:"maxObjects,omitempty"`
}

// BucketKeyInfo represents key permissions on a bucket.
type BucketKeyInfo struct {
	AccessKeyID string      `json:"accessKeyId"`
	Name        string      `json:"name"`
	Permissions Permissions `json:"permissions"`
	BucketLocalAliases []string `json:"bucketLocalAliases"`
}

// DeleteBucketRequest represents a request to delete a bucket.
type DeleteBucketRequest struct {
	ID string `json:"id"`
}

// AddBucketAliasRequest represents a request to add an alias to a bucket.
type AddBucketAliasRequest struct {
	BucketID    string `json:"bucketId"`
	GlobalAlias *string `json:"globalAlias,omitempty"`
	LocalAlias  *LocalAlias `json:"localAlias,omitempty"`
}

// RemoveBucketAliasRequest represents a request to remove an alias from a bucket.
type RemoveBucketAliasRequest struct {
	BucketID    string  `json:"bucketId"`
	GlobalAlias *string `json:"globalAlias,omitempty"`
	LocalAlias  *struct {
		AccessKeyID string `json:"accessKeyId"`
		Alias       string `json:"alias"`
	} `json:"localAlias,omitempty"`
}

// ListBucketsResponse represents the response from listing buckets.
type ListBucketsResponse []BucketListItem

// BucketListItem represents a bucket in the list response.
type BucketListItem struct {
	ID            string   `json:"id"`
	GlobalAliases []string `json:"globalAliases"`
	LocalAliases  []struct {
		AccessKeyID string `json:"accessKeyId"`
		Alias       string `json:"alias"`
	} `json:"localAliases"`
}

// CreateKeyRequest represents a request to create a new API key.
type CreateKeyRequest struct {
	Name string `json:"name,omitempty"`
}

// KeyInfo represents detailed information about an API key.
type KeyInfo struct {
	AccessKeyID     string `json:"accessKeyId"`
	SecretAccessKey string `json:"secretAccessKey,omitempty"`
	Name            string `json:"name"`
	Permissions     struct {
		CreateBucket bool `json:"createBucket"`
	} `json:"permissions"`
	Buckets []KeyBucketInfo `json:"buckets"`
}

// KeyBucketInfo represents bucket permissions for a key.
type KeyBucketInfo struct {
	ID          string      `json:"id"`
	GlobalAliases []string  `json:"globalAliases"`
	LocalAliases []string   `json:"localAliases"`
	Permissions Permissions `json:"permissions"`
}

// ListKeysResponse represents the response from listing keys.
type ListKeysResponse []KeyListItem

// KeyListItem represents a key in the list response.
type KeyListItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// UpdateKeyRequest represents a request to update a key.
type UpdateKeyRequest struct {
	Name        *string `json:"name,omitempty"`
	Allow       *struct {
		CreateBucket bool `json:"createBucket,omitempty"`
	} `json:"allow,omitempty"`
	Deny        *struct {
		CreateBucket bool `json:"createBucket,omitempty"`
	} `json:"deny,omitempty"`
}

// AllowBucketKeyRequest represents a request to grant bucket permissions to a key.
type AllowBucketKeyRequest struct {
	BucketID    string      `json:"bucketId"`
	AccessKeyID string      `json:"accessKeyId"`
	Permissions Permissions `json:"permissions"`
}

// DenyBucketKeyRequest represents a request to revoke bucket permissions from a key.
type DenyBucketKeyRequest struct {
	BucketID    string      `json:"bucketId"`
	AccessKeyID string      `json:"accessKeyId"`
	Permissions Permissions `json:"permissions"`
}

// ErrorResponse represents an error response from the Garage API.
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
