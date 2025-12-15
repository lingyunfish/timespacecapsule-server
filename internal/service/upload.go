package service

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"timespacecapsule/internal/config"
	
	"github.com/google/uuid"
)

// UploadService 上传服务
type UploadService struct {
	config *config.Config
}

// NewUploadService 创建上传服务
func NewUploadService(cfg *config.Config) *UploadService {
	return &UploadService{
		config: cfg,
	}
}

// UploadResult 上传结果
type UploadResult struct {
	URL       string `json:"url"`
	Thumbnail string `json:"thumbnail"`
	Size      int64  `json:"size"`
	Width     int32  `json:"width"`
	Height    int32  `json:"height"`
}

// UploadImage 上传图片
func (s *UploadService) UploadImage(fileName, fileType string, fileSize int64, reader io.Reader) (*UploadResult, error) {
	// 检查文件大小
	if fileSize > s.config.Upload.MaxSize {
		return nil, fmt.Errorf("file size exceeds limit")
	}

	// 检查文件扩展名
	ext := strings.ToLower(filepath.Ext(fileName))
	if ext != "" {
		ext = ext[1:] // 去掉点号
	}
	
	allowExts := strings.Split(s.config.Upload.AllowExts, ",")
	allowed := false
	for _, allowExt := range allowExts {
		if ext == strings.TrimSpace(allowExt) {
			allowed = true
			break
		}
	}
	
	if !allowed {
		return nil, fmt.Errorf("file type not allowed")
	}

	// 生成文件名
	newFileName := fmt.Sprintf("%s_%d.%s", uuid.New().String(), time.Now().Unix(), ext)
	
	// 创建目录结构
	dateDir := time.Now().Format("2006/01/02")
	typeDir := fileType
	if typeDir == "" {
		typeDir = "default"
	}
	
	savePath := filepath.Join(s.config.Upload.SavePath, typeDir, dateDir)
	if err := os.MkdirAll(savePath, 0755); err != nil {
		return nil, err
	}

	// 保存文件
	filePath := filepath.Join(savePath, newFileName)
	file, err := os.Create(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	size, err := io.Copy(file, reader)
	if err != nil {
		return nil, err
	}

	// 生成URL
	url := fmt.Sprintf("/uploads/%s/%s/%s", typeDir, dateDir, newFileName)
	
	// 生成缩略图URL（这里简化处理，实际应该生成真正的缩略图）
	thumbnail := url

	return &UploadResult{
		URL:       url,
		Thumbnail: thumbnail,
		Size:      size,
		Width:     0, // 需要图片处理库来获取实际尺寸
		Height:    0,
	}, nil
}