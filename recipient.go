package main

// Recipient represents a single email recipient parsed from the CSV file.
type Recipient struct {
	FirstName string
	LastName  string
	Email     string
}
