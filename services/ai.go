package services

import (
	"context"
	"fmt"
	"os"

	"github.com/volcengine/volcengine-go-sdk/service/arkruntime"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
	"github.com/volcengine/volcengine-go-sdk/volcengine"
)

type AIClient struct {
	client *arkruntime.Client
}

func NewAIClient() (*AIClient, error) {
	apiKey := os.Getenv("ARK_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("未设置 ARK_API_KEY 环境变量")
	}
	return &AIClient{
		client: arkruntime.NewClientWithApiKey(apiKey),
	}, nil
}

func (c *AIClient) GenerateImage(personURL, clothesURL string) (string, error) {
	ctx := context.Background()

	generateReq := model.GenerateImagesRequest{
		Model:  "doubao-seedream-4-5-251128",
		Prompt: "将图1的服装换为图2的服装",
		Image: []string{
			personURL,
			clothesURL,
		},
		Size:           volcengine.String("2K"),
		ResponseFormat: volcengine.String(model.GenerateImagesResponseFormatURL),
		Watermark:      volcengine.Bool(true),
	}

	imagesResponse, err := c.client.GenerateImages(ctx, generateReq)
	if err != nil {
		return "", fmt.Errorf("generate images error: %v", err)
	}
	if len(imagesResponse.Data) == 0 || imagesResponse.Data[0].Url == nil {
		return "", fmt.Errorf("no image url returned")
	}
	return *imagesResponse.Data[0].Url, nil
}
