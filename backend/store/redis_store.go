package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"quiz-backend/models"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background()

type Store struct {
	Rdb *redis.Client
}

func NewStore(rdb *redis.Client) *Store {
	return &Store{Rdb: rdb}
}

func (s *Store) CreateQuiz(name, description string) (string, error) {
	quizID := uuid.New().String()
	quiz := models.Quiz{
		ID:          quizID,
		Name:        name,
		Description: description,
	}
	quizJSON, err := json.Marshal(quiz)
	if err != nil {
		return "", err
	}
	err = s.Rdb.Set(Ctx, "quiz:"+quizID, quizJSON, 0).Err()
	return quizID, err
}

func (s *Store) AddQuestion(quizID string, question models.Question) (string, error) {
	question.ID = uuid.New().String()
	questionJSON, err := json.Marshal(question)
	if err != nil {
		return "", err
	}
	err = s.Rdb.HSet(Ctx, "quiz:"+quizID+":questions", question.ID, questionJSON).Err()
	return question.ID, err
}

func (s *Store) CreateParticipant(quizID, name string) (string, error) {
	participantID := uuid.New().String()
	participant := models.Participant{
		ID:     participantID,
		Name:   name,
		QuizID: quizID,
		Score:  0,
	}
	participantJSON, err := json.Marshal(participant)
	if err != nil {
		return "", err
	}
	err = s.Rdb.Set(Ctx, "participant:"+participantID, participantJSON, 0).Err()
	if err != nil {
		return "", err
	}
	err = s.Rdb.SAdd(Ctx, "quiz:"+quizID+":participants", participantID).Err()
	return participantID, err
}

func (s *Store) GetParticipant(participantID string) (*models.Participant, error) {
	val, err := s.Rdb.Get(Ctx, "participant:"+participantID).Result()
	if err != nil {
		return nil, err
	}
	var p models.Participant
	err = json.Unmarshal([]byte(val), &p)
	return &p, err
}

func (s *Store) GetQuizInfo(quizID string) (*models.Quiz, error) {
	quizJSON, err := s.Rdb.Get(Ctx, "quiz:"+quizID).Result()
	if err != nil {
		return nil, err
	}
	var quiz models.Quiz
	err = json.Unmarshal([]byte(quizJSON), &quiz)
	return &quiz, err
}

func (s *Store) GetQuestion(quizID, questionID string) (*models.Question, error) {
	questionJSON, err := s.Rdb.HGet(Ctx, "quiz:"+quizID+":questions", questionID).Result()
	if err != nil {
		return nil, err
	}
	var question models.Question
	err = json.Unmarshal([]byte(questionJSON), &question)
	return &question, err
}

func (s *Store) GetNextQuestionID(quizID, participantID string) (string, bool, error) {
	progressKey := fmt.Sprintf("participant:%s:progress:%s", participantID, quizID)

	idx, err := s.Rdb.Get(Ctx, progressKey).Int64()
	if err == redis.Nil {
		idx = 0
	} else if err != nil {
		return "", false, err
	}

	questionIDs, err := s.Rdb.HKeys(Ctx, "quiz:"+quizID+":questions").Result()
	if err != nil {
		return "", false, err
	}
	if int(idx) >= len(questionIDs) {
		return "", true, nil
	}

	nextQuestionID := questionIDs[idx]

	err = s.Rdb.Set(Ctx, progressKey, idx+1, 0).Err()
	if err != nil {
		return "", false, err
	}

	return nextQuestionID, false, nil
}

func (s *Store) RecordAnswer(participantID, questionID, answerText string) (bool, error) {
	// This is a placeholder implementation.
	return false, errors.New("RecordAnswer not fully implemented")
}

func (s *Store) UpdateScore(quizID, participantID string, score int) error {
	return s.Rdb.ZAdd(Ctx, "quiz:"+quizID+":leaderboard", redis.Z{
		Score:  float64(score),
		Member: participantID,
	}).Err()
}

func (s *Store) SetQuestionStartTime(participantID, questionID string) error {
	key := fmt.Sprintf("participant:%s:startTime", participantID)
	value := fmt.Sprintf("%s:%d", questionID, time.Now().Unix())
	return s.Rdb.Set(Ctx, key, value, 0).Err()
}

func (s *Store) GetQuestionStartTime(participantID string) (string, int64, error) {
	key := fmt.Sprintf("participant:%s:startTime", participantID)
	val, err := s.Rdb.Get(Ctx, key).Result()
	if err != nil {
		return "", 0, err
	}
	parts := strings.Split(val, ":")
	if len(parts) != 2 {
		return "", 0, errors.New("invalid start time format")
	}
	startTime, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return "", 0, err
	}
	return parts[0], startTime, nil
}
