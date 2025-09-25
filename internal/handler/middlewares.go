package handler

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// 对请求进行鉴权
func WithAdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		// TODO:改为密码哈希
		if authHeader != "Bearer admin-token" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		c.Next()
	}
}

const (
	PeerUUIDContextKey = "peerUUID"
)

// 绑定到所有操作单个peer的请求
type peerItemRequest struct {
	// `uri:"uuid"` 表示从路径参数 uuid 中获取值
	// `binding:"required,uuid"` 表示这个字段是必须的，且必须是 string 类型的 UUID 格式
	UUID string `uri:"uuid" binding:"required,uuid"`
}

// 对uuid进行绑定和解析
func WithUUIDBinding() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req peerItemRequest

		if err := c.ShouldBindUri(&req); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format in URI: " + err.Error()})
			return
		}

		// 手动将字符串解析为 uuid.UUID 类型
		parsedUUID, err := uuid.Parse(req.UUID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Failed to parse UUID: " + err.Error()})
			return
		}

		c.Set(PeerUUIDContextKey, parsedUUID)
		c.Next()
	}
}

// 用于取出UUID的helper func
func getPeerUUID(c *gin.Context) uuid.UUID {
	val, exists := c.Get(PeerUUIDContextKey)
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "UUID not found in context"})
		return uuid.Nil
	}
	peerUUID, ok := val.(uuid.UUID)
	if !ok {
		log.Println("Error asserting UUID from context")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid UUID type in context"})
		return uuid.Nil
	}
	return peerUUID
}
