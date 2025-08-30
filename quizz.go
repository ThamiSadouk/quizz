package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"strings"
	"time"

	"os"
)

type Question struct {
	ID       uint
	Question string
	Answer   string
}

var questions = make([]Question, 0, 50)

func LoadCSV(filename string) error {
	f, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("error opening file: %w", err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	_, err = reader.Read()
	if err != nil {
		return fmt.Errorf("error reading header: %w", err)
	}

	var i uint = 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("error reading record: %w", err)
		}
		question := Question{
			ID:       i,
			Question: record[0],
			Answer:   record[1],
		}
		i++
		questions = append(questions, question)
	}

	return nil
}

func GetRandomQuestion() (Question, error) {
	if len(questions) == 0 {
		return Question{}, errors.New("no questions available")
	}

	rand.Seed(time.Now().Unix())
	i := rand.Intn(len(questions))
	return questions[i], nil
}

func AnswerQuestion(q Question) (guess string, correct bool, err error) {
	fmt.Print("Your Answer: ")

	guess, err = ReadGuess()
	if err != nil {
		return "", false, err
	}

	// case-insensitive, trim spaces
	ok := strings.EqualFold(strings.TrimSpace(guess), strings.TrimSpace(q.Answer))

	return "", ok, nil
}
