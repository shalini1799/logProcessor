# Log Processor

A concurrent log file processor written in Go that parses production log files using a worker pool and categorizes log lines by severity level.

## Features

- Concurrent processing with configurable worker pool
- Graceful shutdown via OS signals (SIGINT/SIGTERM)
- Categorizes logs by level: INFO, WARN, ERROR
- Structured logging output using Zap

## Usage

```bash
go run main.go
```

Reads `test_log.txt` from the current directory and outputs counts per log level.
