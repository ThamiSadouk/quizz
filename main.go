package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func main() {
	src := flag.String("path", "problems.csv", "source CSV file")
	limit := flag.Int("limit", 10, "max number of questions (0 = all)")
	timeDuration := flag.Int("timer", 5, "timer duration per question")
	flag.Parse()

	if len(flag.Args()) > 0 {
		log.Fatal("Unknown arguments")
	}

	err := LoadCSV(*src)
	if err != nil {
		log.Fatalf("%v\n", err)
	}

	if *limit < 0 {
		log.Fatalf("limit must be greater or equal than zero\n")
	}

	if err := Start(); err != nil {
		log.Fatal(err)
	}

	countRightAnswers, countWrongAnswers, asked := 0, 0, 0

	for *limit == 0 || asked < *limit {
		question, err := GetRandomQuestion()
		if err != nil {
			log.Fatalf("Error getting random question: %v\n", err)
		}

		fmt.Printf("Question : %v?\n", question.Question)

		answerCh := make(chan string, 1)
		errCh := make(chan error, 1)

		go func() {
			input, err := ReadGuess()
			if err != nil {
				errCh <- err
				return
			}
			answerCh <- input
		}()

		dur := time.Duration(*timeDuration) * time.Second
		remaining := dur.Seconds()
		timer := time.NewTimer(dur)
		ticker := time.NewTicker(1 * time.Second)

		fmt.Printf("Time left : %v\n", remaining)

		var guess string

	loopSelect:
		for {
			select {
			case <-ticker.C:
				remaining--
				if remaining < 0 {
					remaining = 0
				}
				fmt.Printf("Time left : %v\n", remaining)
			case <-timer.C:
				fmt.Printf("⏰ Time's up!\n")
				fmt.Printf("R: incorrect (expected %s)\n", question.Answer)
				countWrongAnswers++
				asked++
				break loopSelect
			case g := <-answerCh:
				guess = strings.TrimSpace(g)
				fmt.Printf("A: %s\n", guess)

				if strings.EqualFold(guess, strings.TrimSpace(question.Answer)) {
					countRightAnswers++
				} else {
					countWrongAnswers++
				}
				asked++
				break loopSelect
			case e := <-errCh:
				fmt.Fprintf(os.Stderr, "\nread error: %v\n", e)
				break loopSelect
			}
		}

		// Cleanup timers
		if !timer.Stop() {
			select {
			case <-timer.C: // comme on test si le channel contient une valeur, on la consomme par la même occasion
			default:
			}
		}
		ticker.Stop()

		if *limit > 0 && asked == *limit {
			fmt.Printf("\nTotal number of questions: %d\n", countRightAnswers+countWrongAnswers)
			fmt.Printf("Score — correct: %d, incorrect: %d\n", countRightAnswers, countWrongAnswers)

			fmt.Fprintf(os.Stderr, "Another? (y/n): y")
			line, _ := reader.ReadString('\n')
			line = strings.TrimSpace(line)
			if len(line) > 0 && (line[0] != 'y' && line[0] != 'Y') {
				break
			}
			asked = 0
		}
	}
}

// TODO: PART 1
// DISPLAY THE QUESTION TO THE USER => OK
// CREATE A FUNCTION ANSWER and display if it's right or wrong and go straight to the next question => OK
// KEEP TRACK OF HOW MANY QUESTIONS THEY GET RIGHT AND HOW MANY THEY GET WRONG => OK
// The CSV file should default to problems.csv (example shown below), but the user should be able to set a limited number of questions to answer via a flag. => OK
// You can assume that quizzes will be relatively short (< 100 questions) and will have single word/number answers. => OK
// At the end of the quiz the program should output the total number of questions correct and how many questions there were in total. Questions given invalid answers are considered incorrect. => OK

// TODO: PART 2
// ADD A TIMER (default time limit should be 30 sec but should also be customisable via flag) ==
// Your quiz should stop as soon as the time limit has exceeded. That is, you shouldn’t wait for the user to answer one final questions but should ideally stop the quiz entirely even if you are currently waiting on an answer from the end user. => OK
// Users should be asked to press enter (or some other key) before the timer starts, and then the questions should be printed out to the screen one at a time until the user provides an answer. Regardless of whether the answer is correct or wrong the next question should be asked. => OK
// At the end of the quiz the program should still output the total number of questions correct and how many questions there were in total. Questions given invalid answers or unanswered are considered incorrect. =>>>
