package endback

import (
	"context"
	"fmt"

	"FluxTool/endback/services"
)

// App struct
type App struct {
	ctx         context.Context
	UserService *services.User
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		UserService: services.NewUserService(),
	}
}

// Startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	a.UserService.SetContext(ctx)
	a.UserService.LoadUser()
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}
