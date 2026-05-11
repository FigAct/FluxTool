package endback

import (
	"context"
	"fmt"

	"FluxTool/endback/services"
	"FluxTool/endback/tools"
	"FluxTool/endback/tools/hashTool"
)

// App struct
type App struct {
	ctx          context.Context
	UserService  *services.User
	ToolManager  *tools.Manager
	HashTool     *hashTool.Hasher
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		UserService: services.NewUserService(),
		ToolManager: tools.NewManager(),
		HashTool:    hashTool.NewHasher(),
	}
}

// Startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	a.UserService.SetContext(ctx)
	a.UserService.LoadUser()
	a.HashTool.SetContext(ctx)
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// GetTools 获取工具列表
func (a *App) GetTools() []tools.Tool {
	return a.ToolManager.GetTools()
}
