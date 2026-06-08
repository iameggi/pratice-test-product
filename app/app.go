package app

import (
	"context"
	"log"
	"os/signal"
	"pratice-test/config"
	"pratice-test/controller/handler"
	"pratice-test/rabbitmq"
	"syscall"

	"github.com/gin-gonic/gin"
)

type AppContract interface {
	RegisterRoutes()
	Run()
}

type App struct {
	Router   *gin.Engine
	Config   config.Config
	Handler  *handler.Router
	Consumer *rabbitmq.Consumer // nil when RabbitMQ is not configured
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

	// Tie consumer lifetime to OS signals for graceful shutdown.
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if a.Consumer != nil {
		go a.Consumer.Start(ctx)
	}

	log.Printf("[Server] Listening on port %s", port)
	a.Router.Run(":" + port)
}
