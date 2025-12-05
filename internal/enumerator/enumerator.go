package enumerator

import (
	"context"
	"fmt"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

// BlobInfo contains metadata about a blob
type BlobInfo struct {
	Name string
	Size int64
}

// EnumerateBlobs lists all blobs in a container using pagination
func EnumerateBlobs(ctx context.Context, client *azblob.Client, containerName, prefix string) ([]BlobInfo, int64, error) {
	pager := client.NewListBlobsFlatPager(containerName, &azblob.ListBlobsFlatOptions{
		Prefix: &prefix,
		Include: azblob.ListBlobsInclude{
			Metadata: true,
		},
	})

	var blobs []BlobInfo
	var totalSize int64

	for pager.More() {
		resp, err := pager.NextPage(ctx)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to list blobs: %w", err)
		}

		for _, blob := range resp.Segment.BlobItems {
			if blob.Name == nil || blob.Properties == nil || blob.Properties.ContentLength == nil {
				continue
			}

			blobInfo := BlobInfo{
				Name: *blob.Name,
				Size: *blob.Properties.ContentLength,
			}
			blobs = append(blobs, blobInfo)
			totalSize += blobInfo.Size
		}
	}

	return blobs, totalSize, nil
}
