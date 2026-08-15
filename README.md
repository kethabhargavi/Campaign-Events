# Campaign Events API

A small Go HTTP service that receives delivery events from third-party
providers and exposes campaign-level messaging statistics.

The service is designed around the main challenges in the assignment:

- Providers may retry the same event.
- Events may arrive late or out of order.
- Events need to be validated before processing.
- Campaign statistics should not double-count duplicate events.
- Multiple requests may access the service concurrently.

The implementation prioritises correctness and simplicity over unnecessary
infrastructure, as required by the assignment timebox.

---

## Tech Stack

- Go
- `net/http`
- SQLite
- `database/sql`
- `modernc.org/sqlite`

No frontend, authentication, deployment infrastructure, Kubernetes, or cloud
services were added because they are outside the required scope.

---

## Project Structure

```text
campaign-events/
│
├── main.go             # Application entry point and HTTP server
├── event.go            # Event model
├── validation.go       # Event validation
├── handlers.go         # HTTP handlers
├── store.go            # SQLite persistence and database operations
│
├── NOTES.md            # Requirements, assumptions, scale analysis,
│                       # and angry-marketer scenario
├── BUGS.md             # Debugging exercise findings/status
├── AI_USAGE.md         # AI usage disclosure
├── README.md           # Project documentation
│
├── go.mod
├── go.sum
└── .gitignore