package api

import (
	"context"
	"errors"
)

// ErrNotFound reports a booth that does not exist.
var ErrNotFound = errors.New("not found")

// Booth contains the stored fields of a booth.
type Booth struct {
	ID              int64
	Token           string
	TokenHash       string
	Question        string
	AcceptedAnswers []string
	Flag            string
	Presentation    string
}

// Participant returns only fields safe to send to a participant.
func (b Booth) Participant() ParticipantBooth {
	return ParticipantBooth{
		ID: b.ID, TokenHash: b.TokenHash, Question: b.Question,
		Presentation: b.Presentation,
	}
}

// Admin returns the full booth record for an administrator.
func (b Booth) Admin() AdminBooth {
	answers := b.AcceptedAnswers
	if answers == nil {
		answers = []string{}
	}
	return AdminBooth{
		ID: b.ID, Question: b.Question, AcceptedAnswers: answers,
		Flag: b.Flag, Presentation: b.Presentation, Payload: Payload(b.Token),
	}
}

// Store supplies booth data to the API. ListBooths returns booths ordered by ID.
type Store interface {
	ListBooths(ctx context.Context) ([]Booth, error)
	GetBooth(ctx context.Context, id int64) (Booth, error)
	CreateBooth(ctx context.Context, token string, in BoothInput) (Booth, error)
	UpdateBooth(ctx context.Context, id int64, in BoothInput) (Booth, error)
	DeleteBooth(ctx context.Context, id int64) error
}
