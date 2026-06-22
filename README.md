# Go Event Driven v2 — Learning Workspace

This repository is a personal Go/Golang learning workspace for the Three Dots Labs Event-Driven Go training. It contains progressive exercises and an applied ticketing project that explores asynchronous messaging, routers, CQRS, at-least-once delivery, outbox, read models, and message ordering. It is not production software.

## Learning Goals

- Practice event-driven architecture patterns in Go.
- Use Watermill routers, Redis Streams, SQL subscriptions, and middleware.
- Understand CQRS events and commands.
- Study at-least-once delivery, idempotency, and outbox patterns.
- Build read models and reason about message ordering.
- Connect training exercises to a larger applied project.

## Tech Stack

- Go / Golang
- Watermill
- Redis Streams
- PostgreSQL
- SQLx and lib/pq
- Echo HTTP framework
- Docker Compose for local infrastructure
- Component tests around the applied project

## Application Domain

The applied `project/` module models a ticketing workflow. It combines HTTP APIs, PostgreSQL persistence, domain events, message processing, read models, and command/event flows.

## Architecture Overview

- Numbered folders contain focused training modules.
- `project/` is the applied service that ties the concepts together.
- `go.work` points at the active exercise modules and the applied project.
- Runtime dependencies are provided by local Redis/PostgreSQL containers.

## Project Structure

```text
go-event-driven-v2/
├── 02-async/                      # goroutine basics
├── 03-message-broker/             # publishing/subscribing/NACK/consumer groups
├── 04-router/                     # Watermill router examples
├── 05-events/                     # event marshalling and headers
├── 06-middlewares/                # middleware examples
├── 08-component-tests/            # stubs and component tests
├── 09-cqrs-events/                # event bus and event processor examples
├── 10-at-least-once-delivery/     # idempotent handlers and API idempotency
├── 11-outbox/                     # outbox and SQL subscriptions
├── 12-cqrs-commands/              # commands vs events
├── 13-read-models/                # read model construction
├── project/                       # applied ticketing project
└── go.work
```

## Running Locally

Run commands from the module you want to study. For the applied project:

```bash
cd project
docker compose up -d
export POSTGRES_URL='postgres://user:password@localhost:5432/db?sslmode=disable'
export REDIS_ADDR='localhost:6379'
go run .
```

## Tests

Run tests from specific exercise or project folders:

```bash
cd project
go test ./...
```

Some tests and project flows require local Redis/PostgreSQL containers.

## Configuration / Secrets

- Docker Compose uses local demo credentials such as `POSTGRES_PASSWORD=password`.
- These are training defaults only and not production credentials.
- Keep local `.env` files, keys, generated data, and IDE/tool state out of version control.
- Exercise prompt files are ignored because training content may be copyrighted.

## Notes For Future Study

- Compare direct event publication with outbox-backed publication.
- Review where idempotency keys are introduced and why.
- Study how read models are updated from events.
- Add notes for which modules require running Redis/PostgreSQL locally.
- Keep exercise commits small and tied to the training sequence.

## Git / Remote Publishing

- Intended GitHub repository: `spleen1334/go-event-driven-v2`.
- Publish as a Go event-driven learning workspace.
- Do not publish `exercise.md` files.

## Suggested GitHub Topics

- go
- golang
- learning-project
- event-driven
- watermill
- redis-streams
- postgresql
- cqrs
- outbox-pattern
- idempotency
- messaging
- docker-compose

## Status

- Personal learning workspace.
- Event-driven Go exercises and applied ticketing project.
- Not production software.
