# Email Dispatcher

A concurrent email campaign dispatcher built with Go, implementing a producer-consumer architecture using goroutines and unbuffered channels.

## Why Go?

This project leverages Go's concurrency primitives:

- **Goroutines**: Lightweight threads for concurrent email sending
- **Channels**: Type-safe queues for communicating between goroutines
- **Unbuffered channel**: Guarantees synchronous handoff — the sender is blocked until the receiver is ready

## Architecture

The application follows a producer-consumer pattern:

1. **Producer** reads recipients from `emails.csv` and feeds them into an unbuffered channel
2. **Multiple consumers** (workers) pull recipients from the channel and send emails via SMTP
3. **Unbuffered channel** ensures synchronous transfer — the producer waits until a consumer is ready to receive

> **Key behavior**: With an unbuffered channel, the sender will be blocked until the receiver isn't ready. This means the producer pauses if all consumers are busy, preventing memory buildup and enforcing backpressure.

For detailed architecture diagrams and the QA process, see [ARCHITECTURE.md](ARCHITECTURE.md).

## Quick Start

### 1. Set up Mailpit (Local SMTP Testing)

Mailpit provides a local SMTP server and web UI for testing email delivery without sending real emails.

```sh
docker run -d --restart unless-stopped --name=mailpit -p 8025:8025 -p 1025:1025 axllent/mailpit
```

- **SMTP**: `localhost:1025` (configured in `config.go`)
- **Web UI**: http://localhost:8025

### 2. Prepare Recipients

Edit `emails.csv` with your recipients:

```csv
first_name,last_name,email
John,Doe,john@example.com
Jane,Smith,jane@example.com
```

### 3. Configure SMTP (Optional)

The default SMTP settings in `config.go` are:

```go
SMTPHost = "localhost"
SMTPPort = "1025"
SMTPFrom = "minhaz@minhazlabs.com"
```

Replace these with your own SMTP credentials (e.g., SendGrid, Mailgun, AWS SES) for production use.

### 4. Run the Application

```sh
go run .
```

Or build and run:

```sh
go build -o email-dispatcher.exe .
./email-dispatcher.exe
```

### 5. Verify Emails

Open http://localhost:8025 to view sent emails in the Mailpit web UI.

## Project Structure

| File | Purpose |
|------|---------|
| `main.go` | Orchestration: channel setup, producer goroutine, worker pool |
| `producer.go` | Reads `emails.csv` and sends recipients to the channel |
| `consumer.go` | Email workers that render templates and send via SMTP |
| `template.go` | Email template rendering (parsed once, reused) |
| `recipient.go` | Recipient data model |
| `config.go` | Configuration constants (SMTP, file paths, worker count) |
| `email.tmpl` | Email template (text format) |
| `emails.csv` | Recipient list (first_name, last_name, email) |

## Customization

- **Worker count**: Change `WorkerCount` in `config.go` to control concurrency
- **Email template**: Edit `email.tmpl` to customize the email body
- **SMTP credentials**: Update `SMTPHost`, `SMTPPort`, and `SMTPFrom` in `config.go`

## Goals

1. Use resources efficiently — concurrent email sending without overwhelming the system
2. Send emails concurrently — leverage Go's goroutines and channels for parallel SMTP calls
