package handlers

import (
	"encoding/json"
	"net/http"
	"quiz-backend/models"
	"quiz-backend/store"
	"quiz-backend/websocket"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	Store *store.Store
	Hub   *websocket.Hub
}

func NewAdminHandler(store *store.Store, hub *websocket.Hub) *AdminHandler {
	return &AdminHandler{Store: store, Hub: hub}
}

func (h *AdminHandler) CreateQuiz(c *gin.Context) {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	quizID, err := h.Store.CreateQuiz(req.Name, req.Description)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create quiz"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"quizId": quizID})
}

func (h *AdminHandler) AddQuestion(c *gin.Context) {
	quizID := c.Param("quizId")
	var question models.Question
	if err := c.ShouldBindJSON(&question); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	questionID, err := h.Store.AddQuestion(quizID, question)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add question"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"questionId": questionID})
}

func (h *AdminHandler) EndQuiz(c *gin.Context) {
	quizID := c.Param("quizId")

	message := websocket.QuizEndedMessage{
		Type:    "quiz_ended",
		Message: "The quiz has ended. Final scores will be available shortly.",
	}

	msgBytes, err := json.Marshal(message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create end quiz message"})
		return
	}

	h.Hub.BroadcastToRoom(quizID, msgBytes)

	c.JSON(http.StatusOK, gin.H{"message": "Quiz ended successfully"})
}
