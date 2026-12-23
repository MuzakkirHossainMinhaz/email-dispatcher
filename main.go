package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("=== Email Dispatcher ===")

	recipientChannel := make(chan Recipient)

	// Producer: reads the CSV file and feeds recipients into the channel.
	go func() {
		queued, err := readRecipients(CSVFile, recipientChannel)
		if err != nil {
			fmt.Printf("Producer error: %v\n", err)
			return
		}
		fmt.Printf("Producer finished: %d recipients queued\n", queued)
	}()

	// Consumers: worker goroutines that send emails.
	var wg sync.WaitGroup
	for i := 1; i <= WorkerCount; i++ {
		wg.Add(1)
		go emailWorker(i, recipientChannel, &wg)
	}

	wg.Wait()
	fmt.Println("=== All emails processed ===")
}
