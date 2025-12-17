# mail

A lightweight, production-ready **Golang mail SDK** designed for **business notifications, monitoring, and alerting**.

It provides:

* Async worker pool
* Retry & backoff
* Simple Notify / Alert API
* Safe defaults for production

This library follows **internal-company-style design**, but is published as a **clean public SDK**.

---

## Features

* 📬 SMTP email sending
* ⚙️ Asynchronous worker pool
* 🔁 Automatic retry with backoff
* 🚨 Alert deduplication (process-level)
* 🧩 Clean, minimal public API
* 🛡 Safe defaults (timeouts, retries, workers)

---

## Installation

```bash
go get github.com/Nicolas-Kevin/go-sdks/mail
```

---

## Quick Start

### 1. Create Client

```go
cfg := mail.Config{
    Host:     "smtp.example.com",
    Port:     587,
    Username: "user@example.com",
    Password: "your-smtp-password",
    From:     "alert@example.com",
}

client := mail.New(cfg)
defer client.Close()
```

---

### 2. Send Business Notification

```go
err := client.Notify(context.Background(), mail.Message{
    To:      []string{"dev@example.com"},
    Subject: "Job Finished",
    Body:    "Daily job finished successfully",
})

if err != nil {
    log.Fatal(err)
}
```

> `Notify` is **asynchronous**. It enqueues the message and returns immediately.

---

### 3. Send Alert (with Deduplication)

```go
err := client.Alert(context.Background(), "disk_usage_high", mail.Message{
    To:      []string{"ops@example.com"},
    Subject: "Disk Usage Warning",
    Body:    "Disk usage exceeded 90%",
})
```

* Alerts with the same key are **deduplicated in-process**
* Suitable for monitoring & alerting systems

---

## Configuration

```go
type Config struct {
    Host     string
    Port     int
    Username string
    Password string
    From     string

    Timeout time.Duration // default: 10s
}
```

---

## Options

You may customize behavior using **Option Pattern**:

```go
client := mail.New(cfg,
    mail.WithWorkers(4),
    mail.WithQueueSize(1000),
    mail.WithRetry(3),
)
```

### Available Options

| Option        | Description             | Default |
| ------------- | ----------------------- | ------- |
| WithWorkers   | Number of async workers | 2       |
| WithQueueSize | Message queue buffer    | 100     |
| WithRetry     | Retry attempts          | 3       |

---

## Retry Strategy

* Failed sends are retried automatically
* Exponential backoff is applied
* Retry applies to **SMTP/network errors only**

---

## Concurrency & Safety

* Thread-safe
* Worker pool is managed internally
* Alert deduplication is **process-level only** (not distributed)

---

## Graceful Shutdown

```go
client.Close()
```

* Waits for queued messages to finish
* Stops workers gracefully

---

## Directory Structure

```text
mail/
 ├── client.go      # SMTP send logic
 ├── async.go       # worker pool
 ├── retry.go       # retry & backoff
 ├── notify.go      # Notify / Alert
 └── config.go      # config & options
```

---

## License

MIT License

---

## Disclaimer

This library is intended for:

* Internal business notifications
* Monitoring & alerting systems

It is **not** a bulk marketing email solution.

---

## Roadmap

* [ ] HTML template support
* [ ] Metrics hooks
* [ ] Context-aware retry cancellation

---

## Author

Maintained by **Nicolas-Kevin**.

Contributions and issues are welcome.
