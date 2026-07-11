# Go Service Template

A production-ready starting point for building Go services.

This template provides a clean project structure with sensible defaults so you can spend time building your application instead of repeatedly setting up the same boilerplate.

## Features

* Structured project layout
* Configuration through YAML and environment variables
* HTTP server with graceful shutdown
* Structured logging
* Request logging
* Built-in health endpoint
* CLI for running and managing the application
* Dependency wiring in a single application entry point
* Ready for Docker and production deployments
* Easy to extend without fighting the architecture

---

## Getting Started

Clone the repository.

```bash
git clone https://github.com/your-username/go-service-template.git
```

Enter the project.

```bash
cd go-service-template
```

Install dependencies.

```bash
go mod tidy
```

Start the server.

```bash
go run ./cmd/server serve
```

---

## Configuration

The application can be configured using a configuration file.

By default, configuration is loaded from the standard configuration file. You can specify another file using the `--config` flag.

```bash
go run ./cmd/server serve --config config.yaml
```

Environment variables can also be used to override configuration values, making the template suitable for containerized and cloud deployments.

---

## Project Philosophy

This template aims to provide:

* Clear separation of responsibilities
* Minimal dependencies
* Simple dependency injection
* Explicit application startup
* Predictable project organization
* Production-friendly defaults

It is intentionally lightweight so you can adapt it to projects of any size.

---

## Extending the Template

Typical additions include:

* Database support
* Authentication and authorization
* Background workers
* Caching
* Metrics
* OpenAPI documentation
* Testing
* Migrations
* Object storage
* Message queues

The template is designed so these components can be added without restructuring the project.

---

## Health Check

The application exposes a health endpoint that can be used by load balancers, orchestrators, and monitoring systems to verify that the service is running.

---

## Building

Build the application with:

```bash
go build -o app ./cmd/server
```

Run the binary.

```bash
./app serve
```

---

## Goals

This repository is intended to be a foundation for new Go services that are:

* Easy to understand
* Easy to maintain
* Easy to extend
* Suitable for development and production

Rather than being a framework, it is a starting point that stays out of your way while providing sensible defaults.
