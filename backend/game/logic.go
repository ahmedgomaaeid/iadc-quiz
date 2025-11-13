package game

import (
	"encoding/json"
	"log"
	"quiz-backend/store"
	"quiz-backend/websocket"
	"time"
)

type Logic struct {
	Store *store.Store
	Hub   *websocket.Hub
}

func NewLogic(store *store.Store, hub *websocket.Hub) *Logic {
	return &Logic{Store: store, Hub: hub}
}

func (l *Logic) SendNextQuestionToUser(participantID string) {
	lockKey := "lock:participant:" + participantID
	locked, err := l.Store.Rdb.SetNX(store.Ctx, lockKey, "locked", 10*time.Second).Result()
	if err != nil || !locked {
		log.Println("Could not acquire lock for participant:", participantID)
		return
	}
	defer l.Store.Rdb.Del(store.Ctx, lockKey)

	participant, err := l.Store.GetParticipant(participantID)
	if err != nil {
		log.Println("Failed to get participant:", err)
		return
	}
	quizID := participant.QuizID

	questionID, isLast, err := l.Store.GetNextQuestionID(quizID, participantID)
	if err != nil {
		log.Println("Error getting next question:", err)
		return
	}

	if isLast {
		endMsg := websocket.QuizEndedMessage{
			Type:    "quiz_ended",
			Message: "You have completed the quiz!",
		}
		msgBytes, _ := json.Marshal(endMsg)
		l.Hub.SendToParticipant(participantID, msgBytes)
		return
	}

	question, err := l.Store.GetQuestion(quizID, questionID)
	if err != nil {
		log.Println("Failed to get question details:", err)
		return
	}

	clientAnswers := make([]struct {
		Text string `json:"text"`
	}, len(question.Answers))
	for i, ans := range question.Answers {
		clientAnswers[i].Text = ans.Text
	}

	newQuestionMsg := websocket.NewQuestionMessage{
		Type:             "new_question",
		QuestionID:       question.ID,
		Text:             question.Text,
		Answers:          clientAnswers,
		TimeLimitSeconds: question.TimeLimitSeconds,
	}

	msgBytes, _ := json.Marshal(newQuestionMsg)
	l.Hub.SendToParticipant(participantID, msgBytes)

	l.Store.SetQuestionStartTime(participantID, questionID)

	tolerance := 2 * time.Second
	time.AfterFunc(time.Duration(question.TimeLimitSeconds)*time.Second+tolerance, func() {
		isLocked, _ := l.Store.Rdb.SetNX(store.Ctx, lockKey, "locked", 10*time.Second).Result()
		if isLocked {
			log.Printf("Time's up for participant %s on question %s", participantID, questionID)
			l.SendNextQuestionToUser(participantID)
		}
	})
}
