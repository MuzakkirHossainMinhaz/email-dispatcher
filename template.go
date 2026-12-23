package main

import (
	"bytes"
	"fmt"
	"sync"
	"text/template"
)

var (
	templateOnce sync.Once
	emailTmpl    *template.Template
	templateErr  error
)

// executeTemplate renders the email template for the given recipient.
// The template file is parsed only once and reused across all calls.
func executeTemplate(recipient Recipient) (string, error) {
	templateOnce.Do(func() {
		emailTmpl, templateErr = template.ParseFiles(EmailTemplateFile)
	})
	if templateErr != nil {
		return "", fmt.Errorf("parse email template: %w", templateErr)
	}

	var buf bytes.Buffer
	if err := emailTmpl.Execute(&buf, recipient); err != nil {
		return "", fmt.Errorf("execute email template: %w", err)
	}

	return buf.String(), nil
}
