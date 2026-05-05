package app

import (
	"github.com/go-chi/chi/v5"
	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/database"
	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/http/auth"
	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/http/user"
)

type App struct {
	UserHandler *user.Handler
	AuthHandler *auth.Handler
}

func NewApp(db_url *database.DB) *App {
	// user
	userR := user.NewRepo(db_url)
	userS := user.NewService(userR)
	userH := user.NewHandler(userS)

	// auth
	authR := auth.NewRepo(db_url)
	authS := auth.NewService(authR)
	authH := auth.NewHandler(authS)

	return &App{
		UserHandler: userH,
		AuthHandler: authH,
	}
}

func (a *App) RegiterRoutes(r chi.Router) {
	user.Routes(r, a.UserHandler)
	auth.Routes(r, a.AuthHandler)
}
