package router

import (
	"fmt"
	"github.com/gin-gonic/gin"
)

type Router interface {
	Register(r *gin.Engine)
}

func SetupRouter(r *gin.Engine) *gin.Engine {
	
	r.POST("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"code":    1,
			"message": "pong",
		})
	})

	// todo register router
	routers := []Router{}

	for _, rt := range routers {
		rt.Register(r)
	}

	fmt.Println("setup router success")

	return r
}
