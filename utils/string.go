package utils

import (
	"path/filepath"
	"strings"
)

func GetImageContentType(filePath string) string {
	ext := filepath.Ext(filePath)
	switch strings.ToLower(ext) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg", ".jpe":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	default:
		return "application/octet-stream"
	}
}

func StringsToLower(s string) string {
	return strings.ToLower(s)
}

func TrimScheme(ep string) string {
	ep = strings.TrimPrefix(ep, "https://")
	ep = strings.TrimPrefix(ep, "http://")
	return ep
}
