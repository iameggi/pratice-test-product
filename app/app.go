package app

import (
	"log"
	"pratice-test/config"
	"pratice-test/controller/handler"

	"github.com/gin-gonic/gin"
)

type AppContract interface {
	RegisterRoutes()
	Run()
}

type App struct {
	Router  *gin.Engine
	Config  config.Config
	Handler *handler.Router
}

func Run(app AppContract) {
	app.RegisterRoutes()
	app.Run()
}

func (a *App) RegisterRoutes() {
	a.Handler.RegisterRoutes()
}

func (a *App) Run() {
	port := a.Config.GetServerPort()

	log.Printf("server Run at >> %s", port)
	a.Router.Run(":" + port)
}
