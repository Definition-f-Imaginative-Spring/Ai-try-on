package services

import (
	"context"
	"fmt"
	"github.com/volcengine/ve-tos-golang-sdk/v2/tos"
	"io"
	"os"

	"BOXProject/utils"
)

type TOSClient struct {
	client   *tos.ClientV2
	bucket   string
	endpoint string
}

func NewTOSClient(endpoint, region, bucket, accessKey, secretKey string) (*TOSClient, error) {
	client, err := tos.NewClientV2(endpoint,
		tos.WithRegion(region),
		tos.WithCredentials(tos.NewStaticCredentials(accessKey, secretKey)))
	if err != nil {
		return nil, fmt.Errorf("创建 TOS 客户端失败: %v", err)
	}
	return &TOSClient{
		client:   client,
		bucket:   bucket,
		endpoint: endpoint,
	}, nil
}

func (c *TOSClient) UploadFile(key, filePath string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("打开文件失败: %v", err)
	}
	defer utils.CloseWithLog(f, "file")

	_, err = c.client.PutObjectV2(context.Background(), &tos.PutObjectV2Input{
		PutObjectBasicInput: tos.PutObjectBasicInput{
			Bucket: c.bucket,
			Key:    key,
			ACL:    tos.ACLPublicRead,
		},
		Content: f,
	})
	if err != nil {
		return fmt.Errorf("上传文件失败: %v", err)
	}
	return nil
}

func (c *TOSClient) GetPublicURL(key string) string {
	host := trimScheme(c.endpoint)
	return fmt.Sprintf("https://%s.%s/%s", c.bucket, host, key)
}

func trimScheme(ep string) string {
	ep = removePrefix(ep, "https://")
	ep = removePrefix(ep, "http://")
	return ep
}

func removePrefix(s, prefix string) string {
	if len(s) >= len(prefix) && s[:len(prefix)] == prefix {
		return s[len(prefix):]
	}
	return s
}

func ReadFile(path string) (io.ReadCloser, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	return f, nil
}
