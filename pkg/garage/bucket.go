package garage

import (
	"context"
	"fmt"
	"net/url"
)

// CreateBucket creates a new bucket with optional global or local alias.
func (c *Client) CreateBucket(ctx context.Context, req *CreateBucketRequest) (*BucketInfo, error) {
	var result BucketInfo
	if err := c.post(ctx, "/v2/CreateBucket", req, &result); err != nil {
		return nil, fmt.Errorf("create bucket: %w", err)
	}
	return &result, nil
}

// DeleteBucket deletes a bucket by ID.
func (c *Client) DeleteBucket(ctx context.Context, bucketID string) error {
	path := fmt.Sprintf("/v2/DeleteBucket?id=%s", url.QueryEscape(bucketID))
	if err := c.post(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("delete bucket: %w", err)
	}
	return nil
}

// GetBucketInfo retrieves information about a bucket by ID.
func (c *Client) GetBucketInfo(ctx context.Context, bucketID string) (*BucketInfo, error) {
	path := fmt.Sprintf("/v2/GetBucketInfo?id=%s", url.QueryEscape(bucketID))
	var result BucketInfo
	if err := c.get(ctx, path, &result); err != nil {
		return nil, fmt.Errorf("get bucket info: %w", err)
	}
	return &result, nil
}

// GetBucketByGlobalAlias retrieves a bucket by its global alias.
func (c *Client) GetBucketByGlobalAlias(ctx context.Context, alias string) (*BucketInfo, error) {
	path := fmt.Sprintf("/v2/GetBucketInfo?globalAlias=%s", url.QueryEscape(alias))
	var result BucketInfo
	if err := c.get(ctx, path, &result); err != nil {
		return nil, fmt.Errorf("get bucket by alias: %w", err)
	}
	return &result, nil
}

// ListBuckets lists all buckets.
func (c *Client) ListBuckets(ctx context.Context) ([]BucketListItem, error) {
	var result ListBucketsResponse
	if err := c.get(ctx, "/v2/ListBuckets", &result); err != nil {
		return nil, fmt.Errorf("list buckets: %w", err)
	}
	return result, nil
}

// AddBucketAlias adds a global or local alias to a bucket.
func (c *Client) AddBucketAlias(ctx context.Context, req *AddBucketAliasRequest) (*BucketInfo, error) {
	var result BucketInfo
	if err := c.post(ctx, "/v2/AddBucketAlias", req, &result); err != nil {
		return nil, fmt.Errorf("add bucket alias: %w", err)
	}
	return &result, nil
}

// RemoveBucketAlias removes a global or local alias from a bucket.
func (c *Client) RemoveBucketAlias(ctx context.Context, req *RemoveBucketAliasRequest) (*BucketInfo, error) {
	var result BucketInfo
	if err := c.post(ctx, "/v2/RemoveBucketAlias", req, &result); err != nil {
		return nil, fmt.Errorf("remove bucket alias: %w", err)
	}
	return &result, nil
}
