package api

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBoothInputValidate(t *testing.T) {
	valid := BoothInput{Question: "Question", AcceptedAnswers: []string{"Yes"}, Flag: "CTF{yes}", Presentation: "flag"}
	tests := []struct {
		name  string
		input BoothInput
		ok    bool
	}{
		{"valid", valid, true},
		{"question", BoothInput{AcceptedAnswers: valid.AcceptedAnswers, Flag: valid.Flag, Presentation: valid.Presentation}, false},
		{"answers missing", BoothInput{Question: valid.Question, Flag: valid.Flag, Presentation: valid.Presentation}, false},
		{"answer blank", BoothInput{Question: valid.Question, AcceptedAnswers: []string{"yes", " \t"}, Flag: valid.Flag, Presentation: valid.Presentation}, false},
		{"flag", BoothInput{Question: valid.Question, AcceptedAnswers: valid.AcceptedAnswers, Presentation: valid.Presentation}, false},
		{"presentation", BoothInput{Question: valid.Question, AcceptedAnswers: valid.AcceptedAnswers, Flag: valid.Flag}, false},
		{"flag with trailing newline", BoothInput{Question: valid.Question, AcceptedAnswers: valid.AcceptedAnswers, Flag: "CTF{yes}\n", Presentation: valid.Presentation}, false},
		{"presentation with leading space", BoothInput{Question: valid.Question, AcceptedAnswers: valid.AcceptedAnswers, Flag: valid.Flag, Presentation: " flag"}, false},
		{"question with trailing space", BoothInput{Question: "Question ", AcceptedAnswers: valid.AcceptedAnswers, Flag: valid.Flag, Presentation: valid.Presentation}, false},
		{"answers keep inner whitespace", BoothInput{Question: valid.Question, AcceptedAnswers: []string{" Yes "}, Flag: valid.Flag, Presentation: valid.Presentation}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			if tt.ok {
				assert.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, ErrInvalid)
		})
	}
}

func TestAnswerRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		request AnswerRequest
		ok      bool
	}{
		{"one rune", AnswerRequest{"token", "é"}, true},
		{"200 runes", AnswerRequest{"token", strings.Repeat("é", 200)}, true},
		{"empty token", AnswerRequest{" ", "yes"}, false},
		{"empty answer", AnswerRequest{"token", ""}, false},
		{"blank answer", AnswerRequest{"token", " \n"}, false},
		{"201 runes", AnswerRequest{"token", strings.Repeat("é", 201)}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			if tt.ok {
				assert.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, ErrInvalid)
		})
	}
}

func TestAnswerResponseJSON(t *testing.T) {
	tests := []struct {
		name     string
		response AnswerResponse
		want     string
	}{
		{"wrong omits flag", AnswerResponse{Correct: false}, `{"correct":false}`},
		{"correct has flag", AnswerResponse{Correct: true, Flag: "CTF{yes}"}, `{"correct":true,"flag":"CTF{yes}"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.response)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(data))
		})
	}
}
