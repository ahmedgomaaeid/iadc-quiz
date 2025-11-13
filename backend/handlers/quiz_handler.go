package handlers

import (
	"encoding/json"
	"net/http"
	"quiz-backend/game"
	"quiz-backend/store"
	"quiz-backend/websocket"
	"time"

	"github.com/gin-gonic/gin"
)

type QuizHandler struct {
	Store     *store.Store
	Hub       *websocket.Hub
	GameLogic *game.Logic
}

func NewQuizHandler(store *store.Store, hub *websocket.Hub, gameLogic *game.Logic) *QuizHandler {
	return &QuizHandler{Store: store, Hub: hub, GameLogic: gameLogic}
}

func (h *QuizHandler) GetQuizInfo(c *gin.Context) {
	quizID := c.Param("quizId")
	quiz, err := h.Store.GetQuizInfo(quizID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Quiz not found"})
		return
	}
	c.JSON(http.StatusOK, quiz)
}

func (h *QuizHandler) JoinQuiz(c *gin.Context) {
	quizID := c.Param("quizId")
	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	participantID, err := h.Store.CreateParticipant(quizID, req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to join quiz"})
		return
	}

	joinMsg := websocket.UserJoinedMessage{
		Type:          "user_joined",
		ParticipantID: participantID,
		Name:          req.Name,
	}
	msgBytes, _ := json.Marshal(joinMsg)
	h.Hub.BroadcastToRoom(quizID, msgBytes)

	c.JSON(http.StatusOK, gin.H{"participantId": participantID})
}

func (h *QuizHandler) SubmitAnswer(c *gin.Context) {
	quizID := c.Param("quizId")
	var req struct {
		ParticipantID string `json:"participantId"`
		QuestionID    string `json:"questionId"`
		AnswerText    string `json:"answerText"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	storedQuestionID, startTime, err := h.Store.GetQuestionStartTime(req.ParticipantID)
	if err != nil || req.QuestionID != storedQuestionID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Invalid question or sequence."})
		return
	}

	question, err := h.Store.GetQuestion(quizID, req.QuestionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Question not found"})
		return
	}

	timeTaken := time.Now().Unix() - startTime
	tolerance := 2
	if timeTaken > int64(question.TimeLimitSeconds+tolerance) {
		h.Store.RecordAnswer(req.ParticipantID, req.QuestionID, req.AnswerText)
	} else {
		isCorrect, err := h.Store.RecordAnswer(req.ParticipantID, req.QuestionID, req.AnswerText)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record answer"})
			return
		}
		if isCorrect {
			h.Store.UpdateScore(quizID, req.ParticipantID, 10)
		}
	}

	scoreUpdate := map[string]string{"type": "score_update", "participantId": req.ParticipantID}
	scoreBytes, _ := json.Marshal(scoreUpdate)
	h.Hub.BroadcastToRoom(quizID, scoreBytes)

	h.GameLogic.SendNextQuestionToUser(req.ParticipantID)

	c.JSON(http.StatusOK, gin.H{"message": "Answer submitted"})
}
