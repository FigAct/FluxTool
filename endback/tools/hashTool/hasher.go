package hashTool

import (
	"context"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"os"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// HashResult 哈希计算结果
type HashResult struct {
	FilePath    string `json:"filePath"`
	Algorithm   string `json:"algorithm"`
	Expected    string `json:"expected"`
	Actual      string `json:"actual"`
	Match       bool   `json:"match"`
	Error       string `json:"error,omitempty"`
	FileSize    int64  `json:"fileSize"`
}

// Hasher 哈希工具
type Hasher struct {
	ctx context.Context
}

// NewHasher 创建哈希工具
func NewHasher() *Hasher {
	return &Hasher{}
}

// SetContext 设置上下文
func (h *Hasher) SetContext(ctx context.Context) {
	h.ctx = ctx
}

// SelectFile 选择文件（对话框）
func (h *Hasher) SelectFile() (string, error) {
	return runtime.OpenFileDialog(h.ctx, runtime.OpenDialogOptions{
		Title: "选择文件",
	})
}

// CalculateHash 计算文件哈希
func (h *Hasher) CalculateHash(filePath, algorithm, expected string) HashResult {
	result := HashResult{
		FilePath:  filePath,
		Algorithm: algorithm,
		Expected:  expected,
	}

	// 打开文件
	file, err := os.Open(filePath)
	if err != nil {
		result.Error = fmt.Sprintf("打开文件失败: %v", err)
		return result
	}
	defer file.Close()

	// 获取文件大小
	stat, err := file.Stat()
	if err != nil {
		result.Error = fmt.Sprintf("获取文件信息失败: %v", err)
		return result
	}
	result.FileSize = stat.Size()

	// 创建哈希器
	var hasher hash.Hash
	switch strings.ToLower(algorithm) {
	case "md5":
		hasher = md5.New()
	case "sha1":
		hasher = sha1.New()
	case "sha256":
		hasher = sha256.New()
	default:
		result.Error = fmt.Sprintf("不支持的算法: %s", algorithm)
		return result
	}

	// 计算哈希
	if _, err := io.Copy(hasher, file); err != nil {
		result.Error = fmt.Sprintf("计算哈希失败: %v", err)
		return result
	}

	result.Actual = hex.EncodeToString(hasher.Sum(nil))

	// 比对（如果提供了预期值）
	if expected != "" {
		result.Match = strings.EqualFold(result.Actual, expected)
	}

	return result
}

// GetSupportedAlgorithms 获取支持的算法列表
func (h *Hasher) GetSupportedAlgorithms() []string {
	return []string{"MD5", "SHA1", "SHA256"}
}

// EnableDrop 启用文件拖放监听（全局）
func (h *Hasher) EnableDrop() {
	runtime.OnFileDrop(h.ctx, func(x, y int, paths []string) {
		if len(paths) > 0 {
			runtime.EventsEmit(h.ctx, "file:dropped", paths[0])
		}
	})
}

// DisableDrop 禁用文件拖放监听
func (h *Hasher) DisableDrop() {
	runtime.OnFileDropOff(h.ctx)
}
