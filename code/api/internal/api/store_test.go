package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBoothMappings(t *testing.T) {
	booth := Booth{ID: 7, Token: "token", TokenHash: "hash", Question: "Question", AcceptedAnswers: []string{"yes"}, Flag: "CTF{yes}", Presentation: "flag"}
	assert.Equal(t, ParticipantBooth{ID: 7, TokenHash: "hash", Question: "Question", Presentation: "flag"}, booth.Participant())
	assert.Equal(t, AdminBooth{ID: 7, Question: "Question", AcceptedAnswers: []string{"yes"}, Flag: "CTF{yes}", Presentation: "flag", Payload: "arctf://b/token"}, booth.Admin())
	assert.Equal(t, []string{}, (Booth{}).Admin().AcceptedAnswers)
}
