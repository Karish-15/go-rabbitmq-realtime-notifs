package controller

import (
	"notif/internal/models"
	"notif/internal/mq"

	"github.com/gin-gonic/gin"
)

func SendMessage(c *gin.Context, mq *mq.ConnectionMQ) {
	var notification models.SendNotificationRequest

	err := c.BindJSON(&notification)
	if err != nil {
		c.JSON(400, gin.H{
			"message": "Bad Payload",
		})
	}

	mqMessage := models.MessageMQ{
		UserID:  notification.UserID,
		Message: notification.Msg,
	}
	mq.PublishMessage(&mqMessage)

	c.JSON(200, gin.H{
		"message": "Notification sent successfully",
	})
}
