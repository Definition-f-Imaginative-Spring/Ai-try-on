package utils

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func SaveUpload(r *http.Request, field, dir string) (string, string, error) {
	file, header, err := r.FormFile(field)
	if err != nil {
		return "", "", err
	}
	defer file.Close()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", "", err
	}
	ext := filepath.Ext(header.Filename)
	name := fmt.Sprintf("%s_%d%s", field, time.Now().UnixNano(), ext)
	path := filepath.Join(dir, name)
	out, err := os.Create(path)
	if err != nil {
		return "", "", err
	}
	defer out.Close()
	if _, err := io.Copy(out, file); err != nil {
		return "", "", err
	}
	return path, name, nil
}

func DownloadImage(remoteURL string) (string, error) {
	dir := "downloads"
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("创建下载目录失败: %v", err)
	}
	resp, err := http.Get(remoteURL)
	if err != nil {
		return "", fmt.Errorf("请求远程图片失败: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载图片失败，响应状态码: %d", resp.StatusCode)
	}
	name := fmt.Sprintf("generated_image_%d.jpeg", time.Now().UnixMilli())
	path := filepath.Join(dir, name)
	f, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("创建本地文件失败: %v", err)
	}
	defer f.Close()
	if _, err = io.Copy(f, resp.Body); err != nil {
		return "", fmt.Errorf("写入图片内容失败: %v", err)
	}
	return path, nil
}

func EnsureDir(dir string) error {
	return os.MkdirAll(dir, 0755)
}

func RemoveFile(path string) error {
	return os.Remove(path)
}
