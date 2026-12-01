// Package api defines the HTTP contract shared by API handlers.
package api

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// ErrInvalid identifies invalid request data.
var ErrInvalid = errors.New("invalid request")

// ParticipantBooth is the booth data available to anonymous participants.
type ParticipantBooth struct {
	ID           int64  `json:"id"`
	TokenHash    string `json:"tokenHash"`
	Question     string `json:"question"`
	Presentation string `json:"presentation"`
}

// AdminBooth is the full booth data returned to an administrator.
type AdminBooth struct {
	ID              int64    `json:"id"`
	Question        string   `json:"question"`
	AcceptedAnswers []string `json:"acceptedAnswers"`
	Flag            string   `json:"flag"`
	Presentation    string   `json:"presentation"`
	Payload         string   `json:"payload"`
}

// BoothInput contains the editable fields of a booth.
type BoothInput struct {
	Question        string   `json:"question"`
	AcceptedAnswers []string `json:"acceptedAnswers"`
	Flag            string   `json:"flag"`
	Presentation    string   `json:"presentation"`
}

// Validate checks the booth fields without changing their raw values.
func (b BoothInput) Validate() error {
	if strings.TrimSpace(b.Question) == "" {
		return fmt.Errorf("%w: question is empty", ErrInvalid)
	}
	if len(b.AcceptedAnswers) == 0 {
		return fmt.Errorf("%w: acceptedAnswers is empty", ErrInvalid)
	}
	for i, answer := range b.AcceptedAnswers {
		if strings.TrimSpace(answer) == "" {
			return fmt.Errorf("%w: acceptedAnswers[%d] is empty", ErrInvalid, i)
		}
	}
	if strings.TrimSpace(b.Flag) == "" {
		return fmt.Errorf("%w: flag is empty", ErrInvalid)
	}
	if strings.TrimSpace(b.Presentation) == "" {
		return fmt.Errorf("%w: presentation is empty", ErrInvalid)
	}
	return nil
}

// AnswerRequest is the submitted scan token and answer.
type AnswerRequest struct {
	Token  string `json:"token"`
	Answer string `json:"answer"`
}

// Validate checks the submitted answer without normalizing it.
func (r AnswerRequest) Validate() error {
	if strings.TrimSpace(r.Token) == "" {
		return fmt.Errorf("%w: token is empty", ErrInvalid)
	}
	length := utf8.RuneCountInString(r.Answer)
	if strings.TrimSpace(r.Answer) == "" || length > 200 {
		return fmt.Errorf("%w: answer must be 1-200 characters", ErrInvalid)
	}
	return nil
}

// AnswerResponse contains a flag only when the answer is correct.
type AnswerResponse struct {
	Correct bool   `json:"correct"`
	Flag    string `json:"flag,omitempty"`
}
