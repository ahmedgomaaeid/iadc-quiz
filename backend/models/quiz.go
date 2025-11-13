package models

type Answer struct {
	Text      string `json:"text"`
	IsCorrect bool   `json:"isCorrect"`
}

type Question struct {
	ID               string   `json:"id"`
	Text             string   `json:"text"`
	Answers          []Answer `json:"answers"`
	TimeLimitSeconds int      `json:"timeLimitSeconds"`
}

type Quiz struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Participant struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	QuizID string `json:"quizId"`
	Score  int    `json:"score"`
}
