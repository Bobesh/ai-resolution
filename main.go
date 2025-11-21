package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

const emailJsonl = "data/emails.jsonl"

type Email struct {
	ID       string   `json:"id"`
	From     string   `json:"from"`
	To       []string `json:"to"`
	DateISO  string   `json:"date_iso"`
	Subject  string   `json:"subject"`
	BodyText string   `json:"body_text"`
}

func loadEmails(path string) ([]Email, error) {

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var emails []Email

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Bytes()

		var e Email
		if err := json.Unmarshal(line, &e); err != nil {
			return nil, err
		}
		emails = append(emails, e)
	}

	return emails, nil
}

func main() {

	emails, err := loadEmails(emailJsonl)
	if err != nil {
		panic(err)
	}

	var tasks []Task

	for _, email := range emails {
		task, err := extractTaskFromEmail(email)
		if err != nil {
			fmt.Println("Extraction failed:", err)
			continue
		}

		if task.Task == "" {
			continue
		}

		tasks = append(tasks, task)
	}

	b, _ := json.MarshalIndent(tasks, "", "  ")
	os.WriteFile("tasks.json", b, 0644)

	fmt.Println("DONE → tasks.json")
}
