package main

import (
	"encoding/csv"
	"os"
)

func readRecipients(filename string, recipientChannel chan<- Recipient) ([]Recipient, error) {
	defer close(recipientChannel)

	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var recipients []Recipient
	for _, record := range records[1:] {
		recipient := Recipient{
			FirstName: record[0],
			LastName:  record[1],
			Email:     record[2],
		}

		recipients = append(recipients, recipient)
		recipientChannel <- recipient
	}

	return recipients, nil
}
