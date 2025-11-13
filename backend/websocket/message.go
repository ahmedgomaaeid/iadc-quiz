package websocket

type AdminScoreUpdateMessage struct {
	Type   string `json:"type"`
	Scores []struct {
		ParticipantID string `json:"participantId"`
		Name          string `json:"name"`
		Score         int    `json:"score"`
	} `json:"scores"`
}

type UserJoinedMessage struct {
	Type          string `json:"type"`
	ParticipantID string `json:"participantId"`
	Name          string `json:"name"`
}

type NewQuestionMessage struct {
	Type       string `json:"type"`
	QuestionID string `json:"questionId"`
	Text       string `json:"text"`
	Answers    []struct {
		Text string `json:"text"`
	} `json:"answers"`
	TimeLimitSeconds int `json:"timeLimitSeconds"`
}

type QuizEndedMessage struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}
