package drawings

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

// Blobs stores private PNGs. The blob name is the topic id plus ".png".
type Blobs interface {
	Put(ctx context.Context, name string, png []byte) error
	Get(ctx context.Context, name string) ([]byte, error)
}

// AzureBlobs uses the API's managed identity. No storage key is kept in the app.
type AzureBlobs struct {
	client    *azblob.Client
	container string
}

func NewAzureBlobs(account, container string) (*AzureBlobs, error) {
	account = strings.TrimSpace(account)
	container = strings.TrimSpace(container)
	if !storageName(account) {
		return nil, fmt.Errorf("DRAWING_STORAGE_ACCOUNT is not a storage account name")
	}
	if !containerName(container) {
		return nil, fmt.Errorf("DRAWING_CONTAINER is not a container name")
	}
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		return nil, fmt.Errorf("drawing storage credential: %w", err)
	}
	client, err := azblob.NewClient(fmt.Sprintf("https://%s.blob.core.windows.net/", account), cred, nil)
	if err != nil {
		return nil, fmt.Errorf("drawing storage client: %w", err)
	}
	return &AzureBlobs{client: client, container: container}, nil
}

func (b *AzureBlobs) Put(ctx context.Context, name string, png []byte) error {
	if err := blobName(name); err != nil {
		return err
	}
	_, err := b.client.UploadBuffer(ctx, b.container, name, png, nil)
	if err != nil {
		return fmt.Errorf("store ink drawing: %w", err)
	}
	return nil
}

func (b *AzureBlobs) Get(ctx context.Context, name string) ([]byte, error) {
	if err := blobName(name); err != nil {
		return nil, err
	}
	resp, err := b.client.DownloadStream(ctx, b.container, name, nil)
	if err != nil {
		return nil, fmt.Errorf("read ink drawing: %w", err)
	}
	defer resp.Body.Close()
	png, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("read ink drawing: %w", err)
	}
	if len(png) == 0 {
		return nil, errors.New("stored ink drawing was empty")
	}
	return png, nil
}

func storageName(name string) bool {
	if len(name) < 3 || len(name) > 24 {
		return false
	}
	for _, r := range name {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

func containerName(name string) bool {
	if len(name) < 3 || len(name) > 63 {
		return false
	}
	for _, r := range name {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
			return false
		}
	}
	return !strings.HasPrefix(name, "-") && !strings.HasSuffix(name, "-")
}

func blobName(name string) error {
	if name == "" || strings.Contains(name, "/") || strings.Contains(name, `\`) || strings.Contains(name, "..") {
		return errors.New("ink drawing blob name is invalid")
	}
	if !bytes.HasSuffix([]byte(name), []byte(".png")) {
		return errors.New("ink drawing blob name is invalid")
	}
	return nil
}
