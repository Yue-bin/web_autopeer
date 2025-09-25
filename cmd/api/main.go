package main

import (
	"web_autopeer/internal/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	// 普通用户的路由
	router.GET("/peer/:uuid", handler.WithUUIDBinding(), handler.GetPeerInfoHandler)
	router.GET("/peer/list", handler.PeerListHandler)
	router.POST("/peer/add", handler.AddPeerHandler)

	// 需要管理员权限的路由
	router.DELETE("/peer/:uuid", handler.WithAdminAuth(), handler.WithUUIDBinding(), handler.DeletePeerHandler)
	router.PATCH("/peer/:uuid", handler.WithAdminAuth(), handler.WithUUIDBinding(), handler.UpdatePeerHandler)

	router.Run() // 默认监听 0.0.0.0:8080
}
