package tools

// Tool 工具元数据
type Tool struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Icon        string `json:"icon"`
	IsBuiltin   bool   `json:"isBuiltin"`
}

// Manager 工具管理器
type Manager struct {
	tools []Tool
}

// NewManager 创建工具管理器
func NewManager() *Manager {
	return &Manager{
		tools: []Tool{
			{
				ID:          "file-hash",
				Name:        "文件哈希",
				Description: "计算文件 MD5/SHA1/SHA256 哈希值并支持比对",
				Category:    "文件工具",
				Icon:        "🔐",
				IsBuiltin:   true,
			},
			// 预留插件位置
		},
	}
}

// GetTools 获取所有工具列表
func (m *Manager) GetTools() []Tool {
	return m.tools
}

// GetTool 获取指定工具
func (m *Manager) GetTool(id string) (Tool, bool) {
	for _, t := range m.tools {
		if t.ID == id {
			return t, true
		}
	}
	return Tool{}, false
}

// RegisterTool 注册新工具（插件用）
func (m *Manager) RegisterTool(tool Tool) {
	tool.IsBuiltin = false
	m.tools = append(m.tools, tool)
}
