package azureutil

import (
	"context"
	"fmt"
	"front/config"
	"net/http"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

var mimeExtensions = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

func UploadFile(file []byte) (string, error) {
	client, err := azblob.NewClientWithNoCredential(config.Cache.AzureBlobAccessKey, nil)
	if err != nil {
		return "", err
	}

	mimeType := http.DetectContentType(file)
	ext, ok := mimeExtensions[mimeType]
	if !ok {
		return "", fmt.Errorf("unsupported file type: %s", mimeType)
	}

	fileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	_, err = client.UploadBuffer(context.TODO(), "", fileName, file, nil)
	if err != nil {
		return "", err
	}
	return fileName, nil
}

func DeleteFile(fileName string) error {
	client, err := azblob.NewClientWithNoCredential(config.Cache.AzureBlobAccessKey, nil)
	if err != nil {
		return err
	}

	_, err = client.DeleteBlob(context.TODO(), "", fileName, nil)
	if err != nil {
		return err
	}

	return nil
}

func GetImageUrl(fileName string) string {
	return fmt.Sprintf("%s/%s", config.Cache.AzureImgAccessPrefix, fileName)
}
