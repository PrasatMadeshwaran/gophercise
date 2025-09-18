package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strings"
	"testing"
)

// Refactored function for testability
func RunQuiz(csvData io.Reader, userInput io.Reader, output io.Writer) error {
	reader := csv.NewReader(csvData)
	records, err := reader.ReadAll()
	if err != nil {
		return err
	}

	inputReader := bufio.NewReader(userInput)


	for i, record := range records {
		fmt.Fprintf(output, "Question %d: %s = ", i+1, record[0])
		answer, _ := inputReader.ReadString('\n')
		if strings.TrimSpace(answer) == record[1] {
			fmt.Fprintln(output, "Correct!")
		} else {
			fmt.Fprintf(output, "Incorrect. The correct answer is: %s\n", record[1])
		}
	}

	return nil
}

func TestRunQuiz_AllCorrect(t *testing.T) {
	csv := "2+2,4\n3+3,6\n"
	input := "4\n6\n"
	var out bytes.Buffer

	err := RunQuiz(strings.NewReader(csv), strings.NewReader(input), &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "Question 1: 2+2 = Correct!\nQuestion 2: 3+3 = Correct!\n"
	if out.String() != expected {
		t.Errorf("expected:\n%s\ngot:\n%s", expected, out.String())
	}
}

func TestRunQuiz_SomeIncorrect(t *testing.T) {
	csv := "2+2,4\n3+3,6\n"
	input := "5\n6\n"
	var out bytes.Buffer

	err := RunQuiz(strings.NewReader(csv), strings.NewReader(input), &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "Question 1: 2+2 = Incorrect. The correct answer is: 4\nQuestion 2: 3+3 = Correct!\n"
	if out.String() != expected {
		t.Errorf("expected:\n%s\ngot:\n%s", expected, out.String())
	}
}

func TestRunQuiz_InvalidCSV(t *testing.T) {
	csv := "bad,data"
	var out bytes.Buffer

	err := RunQuiz(strings.NewReader(csv), strings.NewReader(""), &out)
	if err == nil {
		t.Error("expected error for invalid CSV, got nil")
	}
}
