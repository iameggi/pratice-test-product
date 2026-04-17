package main

import (
	"pratice-test/app"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	myApp := app.InitializeApp(router)
	app.Run(myApp)
}
