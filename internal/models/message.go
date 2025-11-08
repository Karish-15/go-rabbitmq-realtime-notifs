package models

type MessageMQ struct {
	UserID  int    `json:"user_id"`
	Message string `json:"message"`
}
