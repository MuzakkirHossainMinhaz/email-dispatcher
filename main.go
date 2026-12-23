package main

import (
	"bytes"
	"fmt"
	"html/template"
	"sync"
)

type Recipient struct {
	FirstName string
	LastName  string
	Email     string
}

func main() {
	fmt.Println("Welcome to the Email Dispatcher")

	recipientChannel := make(chan Recipient)

	go func() {
		recipients, err := readRecipients("emails.csv", recipientChannel)
		if err != nil {
			fmt.Println("Error reading recipients:", err)
			return
		}

		fmt.Println("Recipients:", recipients)
	}()

	var wg sync.WaitGroup

	workerCount := 3
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go emailWorker(i, recipientChannel, &wg)
	}

	wg.Wait()
}

func executeTemplate(recipient Recipient) (string, error) {

	template, err := template.ParseFiles("email.tmpl")
	if err != nil {
		return "", err
	}

	var tmpl bytes.Buffer
	err = template.Execute(&tmpl, recipient)
	if err != nil {
		return "", err
	}

	return tmpl.String(), nil
}
