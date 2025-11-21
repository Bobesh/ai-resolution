package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Task struct {
	SourceEmailID string `json:"source_email_id"`
	Task          string `json:"task"`
	Assignee      string `json:"assignee"`
	DueISO        string `json:"due_iso"`
	Priority      string `json:"priority"`
}

type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Format string `json:"format"`
}

type OllamaResponse struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
}

func callOllamaModel(prompt string) (string, error) {
	body := OllamaRequest{
		Model:  "llama3:8b",
		Prompt: prompt,
		Format: "json",
	}

	j, _ := json.Marshal(body)

	resp, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewReader(j))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var fullResp strings.Builder
	decoder := json.NewDecoder(resp.Body)

	for {
		var chunk OllamaResponse
		if err := decoder.Decode(&chunk); err != nil {
			if err == io.EOF {
				break
			}
			return "", err
		}
		fullResp.WriteString(chunk.Response)
		if chunk.Done {
			break
		}
	}

	trimmed := strings.TrimSpace(fullResp.String())

	return trimmed, nil
}

func extractTaskFromEmail(email Email) (Task, error) {

	prompt := fmt.Sprintf(`
Jsi extraktor úkolů. Z emailu vyber vždy JEDEN nejdůležitější úkol.

EMAIL DATA
--------------------------------
From: %s
To: %v
Sent: %s
Subject: %s
Body:
%s
--------------------------------

ÚKOL:
Vyber nejdůležitější akci (v infinitivu), určuj osobu a deadline podle těchto pravidel:

PRAVIDLA PRO ÚKOL
1) Úkol = konkrétní akce, kterou má někdo provést 
   ("Shromáždit metriky", "Poslat tabulku", "Připravit návrh cílů")
2) Pokud je úkolů více, vyber ten, který je:
   - explicitně delegovaný ("Prosím Honzu…")
   - má nejbližší deadline
   - nebo je nejdůležitější pro dokončení plánu/Q2
3) Úkol MIN 2 slova MAX 6 slov, infinitiv, česky.
4) Název úkolu by měl vždy obsahovat předmět.
 - špatně - Odeslat
 - dobře - Odeslat tabulku
 - špatně - Připravit
 - dobře - Připravit podklady

PRAVIDLA PRO ASSIGNEE
1) Pokud text obsahuje "Prosím [jméno] o …" → assignee = [jméno] v základním tvaru.
2) Pokud obsahuje "Potřebuji od [jméno]…" → assignee = [jméno] v základním tvaru.
3) Pokud autor píše "Pošlu", "Vyřídím", "Připravím" → assignee = autor emailu.
4) Jména musí být vrácena v 1. pádu (Honzu → Honza, Petrovi → Petr, Báru → Bára).

PRAVIDLA PRO DUE_DAY
weekday – určuj pouze den úkolu:
   - Hodnoty: "today", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday".
   - Pokud se v textu objevují fráze odkazující na dnešek např. "dneska", "dnes", "ještě dnes" a podobné tak vrať "today"

PRAVIDLA PRO DUE_TIME
time_hhmm – určuj pouze čas:
   - Pokud je uvedeno například "do 14:00" → vrať "14:00".
   - Pokud čas není uveden → "".

VÝSTUP
Vrať POUZE validní JSON:

{
  "task": "string",
  "assignee": "string",
  "weekday": "string",
  "time_hhmm": "string"
}

Příklad: 
{
"task": "Nakup mléko",
"assignee": "Robert",
"weekday": "today",
"time_hhmm": "12:22"
}

Nesmíš přidat žádný další text mimo JSON.
`, email.From, email.To, email.DateISO, email.Subject, email.BodyText)

	raw, err := callOllamaModel(prompt)
	if err != nil {
		return Task{}, err
	}

	raw = strings.TrimSpace(raw)

	var result struct {
		Task     string `json:"task"`
		Assignee string `json:"assignee"`
		Weekday  string `json:"weekday"`
		TimeHHMM string `json:"time_hhmm"`
	}

	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return Task{}, fmt.Errorf("failed to parse task JSON: %w\nraw: %s", err, raw)
	}

	sentTime, err := time.Parse(time.RFC3339, email.DateISO)
	if err != nil {
		return Task{}, fmt.Errorf("invalid sent time: %w", err)
	}

	due, err := buildDueDate(sentTime, result.Weekday, result.TimeHHMM)
	if err != nil {
		return Task{}, err
	}

	var dueISO string
	if !due.IsZero() {
		dueISO = due.Format(time.RFC3339)
	}

	priority := getPriority(sentTime, due)

	return Task{
		SourceEmailID: email.ID,
		Task:          result.Task,
		Assignee:      result.Assignee,
		DueISO:        dueISO,
		Priority:      priority,
	}, nil
}
