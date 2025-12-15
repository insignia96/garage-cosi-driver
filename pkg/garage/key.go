package garage

import (
	"context"
	"fmt"
	"net/url"
)

// CreateKey creates a new API key.
func (c *Client) CreateKey(ctx context.Context, req *CreateKeyRequest) (*KeyInfo, error) {
	var result KeyInfo
	if err := c.post(ctx, "/v2/CreateKey", req, &result); err != nil {
		return nil, fmt.Errorf("create key: %w", err)
	}
	return &result, nil
}

// DeleteKey deletes an API key by access key ID.
func (c *Client) DeleteKey(ctx context.Context, accessKeyID string) error {
	path := fmt.Sprintf("/v2/DeleteKey?id=%s", url.QueryEscape(accessKeyID))
	if err := c.post(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("delete key: %w", err)
	}
	return nil
}

// GetKeyInfo retrieves information about an API key.
func (c *Client) GetKeyInfo(ctx context.Context, accessKeyID string) (*KeyInfo, error) {
	path := fmt.Sprintf("/v2/GetKeyInfo?id=%s", url.QueryEscape(accessKeyID))
	var result KeyInfo
	if err := c.get(ctx, path, &result); err != nil {
		return nil, fmt.Errorf("get key info: %w", err)
	}
	return &result, nil
}

// ListKeys lists all API keys.
func (c *Client) ListKeys(ctx context.Context) ([]KeyListItem, error) {
	var result ListKeysResponse
	if err := c.get(ctx, "/v2/ListKeys", &result); err != nil {
		return nil, fmt.Errorf("list keys: %w", err)
	}
	return result, nil
}

// UpdateKey updates an API key's metadata.
func (c *Client) UpdateKey(ctx context.Context, accessKeyID string, req *UpdateKeyRequest) (*KeyInfo, error) {
	path := fmt.Sprintf("/v2/UpdateKey?id=%s", url.QueryEscape(accessKeyID))
	var result KeyInfo
	if err := c.post(ctx, path, req, &result); err != nil {
		return nil, fmt.Errorf("update key: %w", err)
	}
	return &result, nil
}

// AllowBucketKey grants bucket permissions to a key.
func (c *Client) AllowBucketKey(ctx context.Context, req *AllowBucketKeyRequest) (*BucketInfo, error) {
	var result BucketInfo
	if err := c.post(ctx, "/v2/AllowBucketKey", req, &result); err != nil {
		return nil, fmt.Errorf("allow bucket key: %w", err)
	}
	return &result, nil
}

// DenyBucketKey revokes bucket permissions from a key.
func (c *Client) DenyBucketKey(ctx context.Context, req *DenyBucketKeyRequest) (*BucketInfo, error) {
	var result BucketInfo
	if err := c.post(ctx, "/v2/DenyBucketKey", req, &result); err != nil {
		return nil, fmt.Errorf("deny bucket key: %w", err)
	}
	return &result, nil
}
