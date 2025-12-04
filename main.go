package main

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type Message struct {
	Text string `json:"text"`
}

type Response struct {
	Status  string `json:"Status"`
	Message string `json:"message"`
}

var messages []Message

func GetHandler(c echo.Context) error {
	return c.JSON(http.StatusOK, &messages) // http.StatusOK, &messages - это статус и данные которые отправляем
}

func PostHandler(c echo.Context) error {
	var message Message
	if err := c.Bind(&message); err != nil { //c.Bind(&message) — это как тот самый сканер, который автоматически преобразует данные из запроса в понятную структуру
		return c.JSON(http.StatusBadRequest, Response{
			Status:  "Error",
			Message: "Could not add the message",
		})
	}
	messages = append(messages, message)
	return c.JSON(http.StatusOK, Response{
		Status:  "OK",
		Message: "Message added successfully",
	})
}

func main() {
	e := echo.New()
	e.GET("/get", GetHandler)
	e.POST("/post", PostHandler)

	e.Start(":8080")
}
