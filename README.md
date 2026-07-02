# Task Microservice

A minimal Go microservice that exposes CRUD endpoints for tasks.  
It demonstrates:
- Structured logging (custom logger with levels)
- Custom tracing (spans with start/end times)
- Unit tests
- In‑memory storage with concurrency safety

## Requirements

- Go 1.22+ (for `PathValue` support)

## Run the service

```bash
go run .