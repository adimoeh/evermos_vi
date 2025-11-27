package http

import (
	"evermos-api/pkg/response"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

type UploadHandler struct{}

func NewUploadHandler(r *gin.Engine) {
	handler := &UploadHandler{}

	upload := r.Group("/upload")
	{
		upload.POST("/image", handler.UploadImage)
	}
}

func (h *UploadHandler) UploadImage(c *gin.Context) {
	// Get file from form
	file, err := c.FormFile("image")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "File tidak ditemukan")
		return
	}

	// Validate file type
	ext := filepath.Ext(file.Filename)
	allowedExts := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
	}

	if !allowedExts[ext] {
		response.Error(c, http.StatusBadRequest, "Tipe file tidak didukung. Gunakan JPG, JPEG, PNG, atau GIF")
		return
	}

	// Validate file size (max 5MB)
	if file.Size > 5*1024*1024 {
		response.Error(c, http.StatusBadRequest, "Ukuran file terlalu besar. Maksimal 5MB")
		return
	}

	// Create uploads directory if not exists
	uploadPath := os.Getenv("UPLOAD_PATH")
	if uploadPath == "" {
		uploadPath = "./uploads"
	}

	if _, err := os.Stat(uploadPath); os.IsNotExist(err) {
		os.MkdirAll(uploadPath, 0755)
	}

	// Generate unique filename
	timestamp := time.Now().Unix()
	filename := fmt.Sprintf("%d_%s", timestamp, file.Filename)
	filepath := filepath.Join(uploadPath, filename)

	// Save file
	if err := c.SaveUploadedFile(file, filepath); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan file")
		return
	}

	// Generate URL
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	fileURL := fmt.Sprintf("%s/uploads/%s", baseURL, filename)

	response.Success(c, http.StatusOK, "File berhasil diupload", gin.H{
		"url":      fileURL,
		"filename": filename,
	})
}