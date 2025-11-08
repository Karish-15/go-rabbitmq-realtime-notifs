package main

import (
	"os"
	"strconv"

	"notif/internal/controller"
	"notif/internal/models"
	"notif/internal/mq"
	"notif/internal/sse"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	r := gin.Default()
	r.GET("", healthCheck)

	manager := sse.NewManager()

	mqConnection := mq.CreateConnectionFromEnv()
	mqConnection.DeclareQueue(os.Getenv("RABBITMQ_QUEUE_NAME"))
	go mqConnection.ConsumeAndHandle(manager)

	r.GET("sse", func(c *gin.Context) {
		handler := sse.HandlerSSE{Manager: manager}
		handler.HandleSSE(c)
	})

	r.GET("send", func(c *gin.Context) {
		controller.SendMessage(c, mqConnection)
	})

	r.GET("create-user/:id", func(c *gin.Context) {
		userId, _ := strconv.Atoi(c.Param("id"))
		manager.AddClient(userId)
		c.JSON(200, gin.H{"user_id": userId})
	})

	err := r.Run("0.0.0.0:8080")
	if err != nil {
		panic(err)
	}
}

func SendMsgTest(c *gin.Context, m *sse.Manager) {
	var req models.SendNotificationRequest

	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "invalid JSON"})
		return
	}

	msgBytes := []byte(req.Msg)

	m.Send(req.UserID, msgBytes)
	c.JSON(200, gin.H{
		"message": "Message Sent Successfully",
	})
}

func healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Server Working!",
	})
}
