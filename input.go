package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var reader = bufio.NewReader(os.Stdin)

func Start() error {
	fmt.Println(`
	   ____        _       
	  / __ \__  __(_)___ _ ___ _
	 / / / / / / / / __  / __  /
	/ /_/ / /_/ / / /_/ / /_/ /
	\___\_\__,_/_/\__,_/\__,_/  
	
	   Press enter to start the game!
	--------------------------------
	`)

	input, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("read error: %w", err)
	}

	input = strings.TrimSpace(input)

	if input != "" {
		fmt.Println("Please press ONLY Enter to start.")
		return Start()
	}

	return nil
}

func ReadGuess() (string, error) {
	for {
		guess, err := reader.ReadString('\n')
		if err != nil {
			return "", err
		}
		guess = strings.TrimSpace(guess)

		if guess == "" {
			fmt.Println("Empty answer, try again:")
			continue
		}

		return guess, nil
	}
}
