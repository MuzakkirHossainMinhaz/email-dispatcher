package main

import (
	"fmt"
	"net/smtp"
	"sync"
	"time"
)

// emailWorker consumes recipients from the channel and sends each one
// an email via SMTP until the channel is closed.
func emailWorker(id int, recipientChannel <-chan Recipient, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Worker %d started\n", id)

	for recipient := range recipientChannel {
		message, err := executeTemplate(recipient)
		if err != nil {
			fmt.Printf("Worker %d: failed to render template for %s: %v\n", id, recipient.Email, err)
			continue
		}

		fmt.Printf("Worker %d: sending email to %s\n", id, recipient.Email)
		if err := smtp.SendMail(SMTPHost+":"+SMTPPort, nil, SMTPFrom, []string{recipient.Email}, []byte(message)); err != nil {
			fmt.Printf("Worker %d: failed to send email to %s: %v\n", id, recipient.Email, err)
			continue
		}

		time.Sleep(1 * time.Second)
		fmt.Printf("Worker %d: email sent to %s\n", id, recipient.Email)
	}

	fmt.Printf("Worker %d finished\n", id)
}
