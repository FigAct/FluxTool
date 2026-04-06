package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// User 用户服务
type User struct {
	ctx       context.Context
	dataDir   string
	avatarDir string
	userData  UserData
}

// UserData 用户数据结构
type UserData struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	HasAvatar bool   `json:"hasAvatar"` // 是否有头像（不存路径，固定位置）
}

// AvatarInfo 头像信息
type AvatarInfo struct {
	HasAvatar bool   `json:"hasAvatar"`
	Data      string `json:"data"`      // base64 数据
	MimeType  string `json:"mimeType"`  // image/png 等
}

// NewUserService 创建用户服务
func NewUserService() *User {
	return &User{
		dataDir:   "./data",
		avatarDir: "./data/avatar",
		userData: UserData{
			ID:        "1",
			Name:      "User",
			Email:     "user@example.com",
			HasAvatar: false,
		},
	}
}

// SetContext 设置上下文
func (u *User) SetContext(ctx context.Context) {
	u.ctx = ctx
}

// LoadUser 加载用户数据
func (u *User) LoadUser() {
	u.loadUser()
}

// 加载用户数据
func (u *User) loadUser() {
	userFile := filepath.Join(u.dataDir, "user.json")
	data, err := os.ReadFile(userFile)
	if err != nil {
		return
	}
	_ = json.Unmarshal(data, &u.userData)
}

// 保存用户数据
func (u *User) saveUser() error {
	if err := os.MkdirAll(u.dataDir, 0755); err != nil {
		return err
	}
	userFile := filepath.Join(u.dataDir, "user.json")
	data, err := json.MarshalIndent(u.userData, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(userFile, data, 0644)
}

// 获取头像路径
func (u *User) avatarPath() string {
	return filepath.Join(u.avatarDir, "avatar.png")
}

// GetUser 获取用户信息
func (u *User) GetUser() UserData {
	// 检查头像文件是否存在
	u.userData.HasAvatar = u.hasAvatarFile()
	return u.userData
}

// 检查头像文件是否存在
func (u *User) hasAvatarFile() bool {
	_, err := os.Stat(u.avatarPath())
	return !os.IsNotExist(err)
}

// UpdateUser 更新用户信息
func (u *User) UpdateUser(name, email string) error {
	u.userData.Name = name
	u.userData.Email = email
	return u.saveUser()
}

// SetPhoto 设置头像（选择并复制到应用目录）
func (u *User) SetPhoto() (string, error) {
	selection, err := runtime.OpenFileDialog(u.ctx, runtime.OpenDialogOptions{
		Title: "选择头像",
		Filters: []runtime.FileFilter{
			{DisplayName: "图片文件 (*.png, *.jpg, *.jpeg)", Pattern: "*.png;*.jpg;*.jpeg"},
		},
	})
	if err != nil {
		return "", err
	}
	if selection == "" {
		return "", nil // 用户取消
	}

	// 读取选择的图片
	data, err := os.ReadFile(selection)
	if err != nil {
		return "", fmt.Errorf("读取图片失败: %w", err)
	}

	// 确保头像目录存在
	if err := os.MkdirAll(u.avatarDir, 0755); err != nil {
		return "", fmt.Errorf("创建目录失败: %w", err)
	}

	// 保存为固定位置
	avatarFile := u.avatarPath()
	if err := os.WriteFile(avatarFile, data, 0644); err != nil {
		return "", fmt.Errorf("保存头像失败: %w", err)
	}

	// 更新用户数据
	u.userData.HasAvatar = true
	if err := u.saveUser(); err != nil {
		return "", err
	}

	return avatarFile, nil
}

// GetAvatar 获取头像数据（base64）
func (u *User) GetAvatar() AvatarInfo {
	avatarFile := u.avatarPath()
	data, err := os.ReadFile(avatarFile)
	if err != nil {
		return AvatarInfo{HasAvatar: false}
	}

	// 检测 mime 类型
	mimeType := "image/png"
	if len(data) > 0 {
		if data[0] == 0xFF && data[1] == 0xD8 {
			mimeType = "image/jpeg"
		} else if data[0] == 0x89 && data[1] == 0x50 {
			mimeType = "image/png"
		}
	}

	// 转为 base64
	base64Data := base64.StdEncoding.EncodeToString(data)
	return AvatarInfo{
		HasAvatar: true,
		Data:      fmt.Sprintf("data:%s;base64,%s", mimeType, base64Data),
		MimeType:  mimeType,
	}
}

// GetAvatarBase64 获取纯 base64 字符串（不含 data URI 前缀）
func (u *User) GetAvatarBase64() string {
	avatarFile := u.avatarPath()
	data, err := os.ReadFile(avatarFile)
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(data)
}

// ClearAvatar 清除头像
func (u *User) ClearAvatar() error {
	avatarFile := u.avatarPath()
	if err := os.Remove(avatarFile); err != nil && !os.IsNotExist(err) {
		return err
	}
	u.userData.HasAvatar = false
	return u.saveUser()
}


