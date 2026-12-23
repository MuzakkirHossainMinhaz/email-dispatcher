# Architecture

This document describes the architecture of the Email Dispatcher application.

## Overview

The application implements a producer-consumer pattern for concurrent email dispatch:

```
              ┌─────────────┐
              │ emails.csv  │ (Input)
              └──────┬──────┘
                     │
                     ▼
              ┌─────────────┐
              │  Producer   │ (reads CSV → channel)
              └──────┬──────┘
                     │
                     ▼
┌─────────────────────────────────────────┐
│           Unbuffered Channel            │ (Capacity = 0)
│ (sender blocked until receiver ready)   │
└────────────────────┬────────────────────┘
                     │
                     ▼
       ┌─────────────────────────────┐
       │ Consumers (Worker Pool)     │
       │ ┌─────────┐ ┌─────────┐     │
       │ │Worker 1 │ │Worker 2 │ ... │
       │ └────┬────┘ └────┬────┘     │
       └─────┼────────────┼──────────┘
             │            │
             └─────┬──────┘
                   ▼
            ┌──────────────┐
            │ SMTP Service │ (Mailpit / other)
            └──────────────┘
```

## Components

### Producer (`producer.go`)

- **Purpose**: Reads `emails.csv` and feeds recipients into the unbuffered channel
- **Behavior**:
  - Opens and parses the CSV file
  - Skips the header row
  - Validates each row has at least 3 fields (first_name, last_name, email)
  - Sends each `Recipient` struct to the channel
  - Closes the channel when all recipients are sent
- **Blocking**: With an unbuffered channel, the producer blocks on each send until a consumer is ready to receive

### Unbuffered Channel

- **Capacity**: 0 (unbuffered)
- **Synchronous guarantee**: `sender will be blocked until receiver isn't ready`
- **Backpressure**: If all consumers are busy processing emails, the producer pauses, preventing memory buildup
- **Usage**: `recipientChannel := make(chan Recipient)`

### Consumers (`consumer.go`)

- **Worker pool**: Configurable number of goroutines (default: 3)
- **Behavior**:
  - Waits for recipients from the channel
  - Renders the email template for each recipient
  - Sends the email via SMTP
  - Continues until the channel is closed
- **Concurrency**: Multiple workers process emails in parallel

### Template (`template.go`)

- **Purpose**: Renders email content from `email.tmpl`
- **Optimization**: Template is parsed once on first use (`sync.Once`) and reused
- **Format**: Plain text (using `text/template`)

### SMTP Service

- **Default**: Mailpit (localhost:1025) for local testing
- **Configurable**: Replace with any SMTP service (SendGrid, Mailgun, AWS SES, etc.)
- **Connection**: SMTP client in each worker sends emails independently

## Data Flow

1. CSV file → Producer parses rows → `Recipient` structs
2. Producer sends each `Recipient` to unbuffered channel
3. Channel blocks producer until a consumer is ready
4. Consumer receives `Recipient`, renders template, sends via SMTP
5. Consumer completes and waits for next recipient
6. Process repeats until channel is closed

## Goals

| Goal | Implementation |
|------|----------------|
| Use resources efficiently | Unbuffered channel provides backpressure; producer pauses when consumers are busy |
| Send emails concurrently | Multiple worker goroutines process emails in parallel via SMTP |

## Configuration

All configuration is centralized in `config.go`:

- `CSVFile`: Path to recipients CSV
- `EmailTemplateFile`: Path to email template
- `SMTPHost`, `SMTPPort`: SMTP server configuration
- `SMTPFrom`: Sender email address
- `WorkerCount`: Number of concurrent workers
