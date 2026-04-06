package endback

import (
	"FluxTool/endback/services"
	"context"
	"fmt"
)

// App struct
type App struct {
	ctx         context.Context
	userService *services.User
}

// NewApp creates a new App application struct
func NewApp() *App {
	userService, err := services.NewUserService()
	if err != nil {
		
	}
	return &App{
		userService: userService,
	}
}

// Startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}
