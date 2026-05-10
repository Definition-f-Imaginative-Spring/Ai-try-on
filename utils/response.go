package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type Response struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    struct {
		RemoteURL  string `json:"remote_url"`
		LocalPath  string `json:"local_path"`
		ServedPath string `json:"served_path,omitempty"`
	} `json:"data"`
}

func SendResponse(w http.ResponseWriter, code, message, remoteURL, localPath string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST,GET,OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	resp := Response{Code: code, Message: message}
	resp.Data.RemoteURL = remoteURL
	resp.Data.LocalPath = localPath
	resp.Data.ServedPath = ToServedPath(localPath)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		// 记录日志但不影响响应
		fmt.Printf("Encode response error: %v\n", err)
	}
}

func ToServedPath(p string) string {
	if p == "" {
		return ""
	}
	s := strings.ReplaceAll(p, "\\", "/")
	if strings.HasPrefix(s, "/downloads/") {
		return s
	}
	if strings.HasPrefix(s, "downloads/") {
		return "/" + s
	}
	if idx := strings.Index(s, "/downloads/"); idx >= 0 {
		return s[idx:]
	}
	if idx := strings.Index(s, "downloads/"); idx >= 0 {
		return "/" + s[idx:]
	}
	return ""
}
