//go:build wireinject
// +build wireinject

package app

import (
	"pratice-test/config"
	"pratice-test/controller/handler"

	"github.com/gin-gonic/gin"
	"github.com/google/wire"
)

func InitializeApp(router *gin.Engine) *App {
	wire.Build(
		config.NewViperConfig,

		ProvideJWTSecret,
		ProvideJWTExpiration,

		GatewayBindingSet,
		UsecaseSet,
		MQConsumerSet,

		wire.Struct(new(handler.Router), "*"),
		wire.Struct(new(App), "*"),
	)
	return nil
}
