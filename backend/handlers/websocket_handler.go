package handlers

import (
	"log"
	"net/http"
	"quiz-backend/game"
	"quiz-backend/websocket"

	"github.com/gin-gonic/gin"
	ws "github.com/gorilla/websocket"
)

type WebSocketHandler struct {
	Hub       *websocket.Hub
	GameLogic *game.Logic
	Upgrader  ws.Upgrader
}

func NewWebSocketHandler(hub *websocket.Hub, gameLogic *game.Logic) *WebSocketHandler {
	return &WebSocketHandler{
		Hub:       hub,
		GameLogic: gameLogic,
		Upgrader: ws.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

func (h *WebSocketHandler) HandleAdminWebSocket(c *gin.Context) {
	quizID := c.Param("quizId")
	conn, err := h.Upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("Failed to upgrade admin connection:", err)
		return
	}

	client := websocket.NewClient(h.Hub, conn, quizID, "admin")
	h.Hub.Register <- client

	go client.WritePump()
	go client.ReadPump()
}

func (h *WebSocketHandler) HandleUserWebSocket(c *gin.Context) {
	quizID := c.Param("quizId")
	participantID := c.Param("participantId")

	conn, err := h.Upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("Failed to upgrade user connection:", err)
		return
	}

	client := websocket.NewClient(h.Hub, conn, quizID, participantID)
	h.Hub.Register <- client

	go client.WritePump()
	go client.ReadPump()

	h.GameLogic.SendNextQuestionToUser(participantID)
}
