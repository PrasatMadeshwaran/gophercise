package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"

	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	fmt.Println("Welcome to the quiz game!")
	flag.String("limit", "30", "Set the time limit for each question in seconds")
	flag.Parse()
	limitFlag := flag.Lookup("limit")

	fmt.Printf("You have %s seconds to answer each of the questions.\n", limitFlag.Value.String())

	var limit int64
	var err error

	limit, err = strconv.ParseInt(limitFlag.Value.String(), 10, 64)
	if err != nil {
		fmt.Println("Failed to parse time limit:", err)
		return
	}

	file, err := os.Open("problems.csv")
	if err != nil {
		fmt.Println("Failed to open the CSV file:", err)
		return
	}
	defer func() {
		if err := file.Close(); err != nil {
			fmt.Println("Failed to close the CSV file:", err)
		}
	}()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		fmt.Println("Failed to read the CSV file:", err)
		return
	}

	inputReader := bufio.NewReader(os.Stdin)
	correctAnsCount := struct{ Count int }{}
	incorrectAnsCount := struct{ Count int }{}

	for i, record := range records {
		inputChan := make(chan string)
		go func() {
			fmt.Printf("Question %d: %s = ", i+1, record[0])
			answer, err := inputReader.ReadString('\n')
			if err != nil {
				fmt.Println("Failed to read from the standard input:", err)
				return
			}
			inputChan <- strings.TrimSpace(answer)
		}()

		timer := time.NewTimer(time.Duration(limit) * time.Second)
		select {
		case answer := <-inputChan:
			if answer == record[1] {
				fmt.Println("Correct!")
				correctAnsCount.Count++
			} else {
				fmt.Printf("Incorrect. The correct answer is: %s\n", record[1])
				incorrectAnsCount.Count++
			}
		case <-timer.C:
			fmt.Println("Time's up!")
			incorrectAnsCount.Count++
			inputChan <- "TIME'S UP!"
			continue
		}

	}
	fmt.Printf("You got %d correct and %d incorrect answers.\n", correctAnsCount.Count, incorrectAnsCount.Count)
}
