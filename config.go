package main

const (
	// CSVFile is the path to the recipients CSV file.
	CSVFile = "emails.csv"

	// EmailTemplateFile is the path to the email template.
	EmailTemplateFile = "email.tmpl"

	// SMTPHost and SMTPPort configure the SMTP server (Mailpit in dev).
	SMTPHost = "localhost"
	SMTPPort = "1025"

	// SMTPFrom is the sender address used for all outgoing emails.
	SMTPFrom = "minhaz@minhazlabs.com"

	// WorkerCount is the number of concurrent email worker goroutines.
	WorkerCount = 3
)
