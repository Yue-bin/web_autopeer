package handler

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// 获取单个peer请求内容的处理函数
func GetPeerInfoHandler(c *gin.Context) {
	peerUUID := getPeerUUID(c)
	if peerUUID == uuid.Nil {
		return
	}
	log.Printf("Getting info for peer with UUID: %s\n", peerUUID.String())
	c.JSON(200, gin.H{
		"peer": "peer_info",
	})
}

// 获取peer请求列表的处理函数
func PeerListHandler(c *gin.Context) {
	log.Println("PeerListHandler called")
	c.JSON(200, gin.H{
		"peers": []string{"peer1", "peer2"},
	})
}

// 添加peer请求的处理函数
func AddPeerHandler(c *gin.Context) {
	log.Println("AddPeerHandler called")
	c.JSON(200, gin.H{
		"message": "peer added",
	})
}

// 删除peer请求的处理函数
func DeletePeerHandler(c *gin.Context) {
	peerUUID := getPeerUUID(c)
	if peerUUID == uuid.Nil {
		return
	}
	log.Printf("Deleting peer with UUID: %s\n", peerUUID.String())
	c.JSON(200, gin.H{
		"message": "peer deleted",
	})
}

// 更新peer请求的处理函数
// 在此处理更新peer信息和将peer请求状态更新为已批准
func UpdatePeerHandler(c *gin.Context) {
	peerUUID := getPeerUUID(c)
	if peerUUID == uuid.Nil {
		return
	}
	log.Printf("Updating peer with UUID: %s\n", peerUUID.String())
	c.JSON(200, gin.H{
		"message": "peer updated",
	})
}
