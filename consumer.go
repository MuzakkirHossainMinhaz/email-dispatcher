package main

import (
	"fmt"
	"net/smtp"
	"sync"
	"time"
)

func emailWorker(id int, recipientChannel <-chan Recipient, wg *sync.WaitGroup) {
	defer wg.Done()
	for recipient := range recipientChannel {
		// Process the recipient
		smtpHost := "localhost"
		smtpPort := "1025"

		message, err := executeTemplate(recipient)
		if err != nil {
			fmt.Printf("Worker: %d, Error executing template for %s: %v\n", id, recipient.Email, err)
			continue
		}

		fmt.Printf("Worker %d Sending email to %s\n", id, recipient.Email)
		err = smtp.SendMail(smtpHost+":"+smtpPort, nil, "minhaz@minhazlabs.com", []string{recipient.Email}, []byte(message))
		if err != nil {
			println("Error sending email to", recipient.Email, ":", err.Error())
		}

		time.Sleep(1 * time.Second)
		fmt.Printf("Email sent to %s\n", recipient.Email)
	}
}
