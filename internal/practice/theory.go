package practice

import (
	"errors"
	"fmt"
)

var (
	ErrNoTheoryAnswer      = errors.New("no theory questions answered")
	ErrInvalidTheoryChoice = errors.New("theory choice is outside its question")
)

type TheoryOutcome string

const (
	TheoryCorrect    TheoryOutcome = "correct"
	TheoryIncorrect  TheoryOutcome = "incorrect"
	TheoryUnanswered TheoryOutcome = "unanswered"
)

type TheoryResult struct {
	Score    int
	Outcomes []TheoryOutcome
}

// GradeTheory awards one point for each correct selection. Zero represents a skipped question.
func GradeTheory(optionCounts, key, answers []int) (TheoryResult, error) {
	if len(key) == 0 || len(key) != len(optionCounts) {
		return TheoryResult{}, errors.New("theory key must match the questions")
	}
	if len(answers) != len(optionCounts) {
		return TheoryResult{}, ErrInvalidTheoryChoice
	}

	result := TheoryResult{Outcomes: make([]TheoryOutcome, len(key))}
	var answered bool
	for i, correct := range key {
		if correct < 1 || correct > optionCounts[i] {
			return TheoryResult{}, fmt.Errorf("invalid answer key for question %d", i+1)
		}
		answer := answers[i]
		switch {
		case answer < 0 || answer > optionCounts[i]:
			return TheoryResult{}, ErrInvalidTheoryChoice
		case answer == 0:
			result.Outcomes[i] = TheoryUnanswered
		case answer == correct:
			result.Outcomes[i] = TheoryCorrect
			result.Score++
			answered = true
		default:
			result.Outcomes[i] = TheoryIncorrect
			answered = true
		}
	}
	if !answered {
		return TheoryResult{}, ErrNoTheoryAnswer
	}
	return result, nil
}
