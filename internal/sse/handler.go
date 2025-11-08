package sse

import (
	"fmt"
	"log"
	"strconv"

	"github.com/gin-gonic/gin"
)

type HandlerSSE struct {
	Manager *Manager
}

func (handler *HandlerSSE) HandleSSE(c *gin.Context) {
	userID, err := strconv.Atoi(c.Query("user_id"))
	if err != nil {
		c.JSON(400, gin.H{
			"message": "userID not passed in parameter",
		})
		return
	}

	ch := handler.Manager.AddClient(userID)
	defer handler.Manager.RemoveClient(userID)

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	ctx := c.Request.Context()

	for {
		select {
		case msg := <-ch:
			_, err := fmt.Fprintf(c.Writer, "data: %s\n\n", msg)
			if err != nil {
				log.Print("Cant write message to writer")
			}

			c.Writer.Flush()

		case <-ctx.Done():
			return
		}
	}
}
