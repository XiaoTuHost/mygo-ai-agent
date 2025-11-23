package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"mygo-ai-agent/config"
	"mygo-ai-agent/pkg/database"
	"mygo-ai-agent/router"
)

func main() {

	cfg := config.Get()
	fmt.Println(cfg)

	database.InitMySQL()
	//database.AutoMigrate()
	database.InitPostgresDB()

	r := gin.Default()
	router.SetupRouter(r)

	r.Run(":8080")
}
