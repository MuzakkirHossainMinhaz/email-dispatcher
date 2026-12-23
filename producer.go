package main

import (
	"encoding/csv"
	"fmt"
	"os"
)

// readRecipients reads recipients from the CSV file and sends each one
// on the provided channel. It returns the number of recipients queued.
// The channel is always closed before this function returns.
func readRecipients(filename string, recipientChannel chan<- Recipient) (int, error) {
	defer close(recipientChannel)

	file, err := os.Open(filename)
	if err != nil {
		return 0, fmt.Errorf("open recipients file: %w", err)
	}
	defer file.Close()

	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return 0, fmt.Errorf("read recipients csv: %w", err)
	}
	if len(records) < 2 {
		return 0, fmt.Errorf("recipients csv %q has no data rows", filename)
	}

	queued := 0
	for i, record := range records {
		if i == 0 {
			continue // skip header row
		}
		if len(record) < 3 {
			return queued, fmt.Errorf("recipients csv row %d has %d fields, expected at least 3", i+1, len(record))
		}

		recipientChannel <- Recipient{
			FirstName: record[0],
			LastName:  record[1],
			Email:     record[2],
		}
		queued++
	}

	return queued, nil
}
