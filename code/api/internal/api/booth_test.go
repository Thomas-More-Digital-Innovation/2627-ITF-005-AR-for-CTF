package api

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			if (err == nil) != tt.ok || (err != nil && !errors.Is(err, ErrInvalid)) {
				t.Fatalf("Validate() = %v, want valid=%v", err, tt.ok)
			}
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
			if (err == nil) != tt.ok || (err != nil && !errors.Is(err, ErrInvalid)) {
				t.Fatalf("Validate() = %v, want valid=%v", err, tt.ok)
			}
		})
	}
}

func TestAnswerResponseFlagOmitted(t *testing.T) {
	data, err := json.Marshal(AnswerResponse{Correct: false})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"correct":false}` {
		t.Fatalf("response = %s", data)
	}
}
