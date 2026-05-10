package handlers

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"BOXProject/services"
	"BOXProject/utils"
)

type Handler struct {
	aiClient  *services.AIClient
	tosClient *services.TOSClient
	prefix    string
}

func NewHandler(aiClient *services.AIClient, tosClient *services.TOSClient, prefix string) *Handler {
	return &Handler{
		aiClient:  aiClient,
		tosClient: tosClient,
		prefix:    prefix,
	}
}

func (h *Handler) GenerateImage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		utils.SendResponse(w, "fail", "仅支持POST请求", "", "")
		return
	}
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		utils.SendResponse(w, "fail", fmt.Sprintf("解析表单失败: %v", err), "", "")
		return
	}

	personLocal, personName, err := utils.SaveUpload(r, "person", "uploads")
	if err != nil {
		utils.SendResponse(w, "fail", fmt.Sprintf("保存人物图片失败: %v", err), "", "")
		return
	}
	clothesLocal, clothesName, err := utils.SaveUpload(r, "clothes", "uploads")
	if err != nil {
		utils.SendResponse(w, "fail", fmt.Sprintf("保存服装图片失败: %v", err), "", "")
		return
	}

	personKey := h.prefix + "person/" + personName
	clothesKey := h.prefix + "clothes/" + clothesName

	if err := h.tosClient.UploadFile(personKey, personLocal); err != nil {
		utils.SendResponse(w, "fail", fmt.Sprintf("上传人物图片失败: %v", err), "", "")
		return
	}
	if err := h.tosClient.UploadFile(clothesKey, clothesLocal); err != nil {
		utils.SendResponse(w, "fail", fmt.Sprintf("上传服装图片失败: %v", err), "", "")
		return
	}

	personURL := h.tosClient.GetPublicURL(personKey)
	clothesURL := h.tosClient.GetPublicURL(clothesKey)

	remoteURL, err := h.aiClient.GenerateImage(personURL, clothesURL)
	if err != nil {
		utils.SendResponse(w, "fail", fmt.Sprintf("生成图片失败: %v", err), "", "")
		return
	}

	localPath, err := utils.DownloadImage(remoteURL)
	if err != nil {
		utils.SendResponse(w, "fail", fmt.Sprintf("下载图片失败: %v", err), remoteURL, "")
		return
	}

	if err := os.Remove(personLocal); err != nil {
		log.Printf("清理临时文件失败（person）：%v", err)
	}
	if err := os.Remove(clothesLocal); err != nil {
		log.Printf("清理临时文件失败（clothes）：%v", err)
	}

	utils.SendResponse(w, "success", "图片生成并下载成功", remoteURL, localPath)
}

func (h *Handler) ServeHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" || r.URL.Path == "/index.html" {
		http.ServeFile(w, r, "web/index.html")
		return
	}
	http.NotFound(w, r)
}
