# AI Usage Disclosure

I used AI tools during this assignment, mainly ChatGPT. The assignment allowed
AI usage, so I used it as a development and learning assistant while building
the project.

## Tools Used

### ChatGPT

I used ChatGPT for:

- Understanding the assignment and breaking it into smaller tasks.
- Discussing how to handle duplicate events and provider retries.
- Thinking through the SQLite database design.
- Understanding validation and batch processing.
- Troubleshooting Go errors and dependency issues.
- Creating PowerShell commands to test the API.
- Discussing the scaling and "angry marketer" questions.
- Reviewing the README and other documentation.

I also used it to explain Go concepts when I was not familiar with something.

## One Suggestion I Changed

One approach I considered was keeping campaign counters in memory and
incrementing them whenever an event arrived.

I decided not to do that because duplicate events, late events, and concurrent
requests could make the counters difficult to keep correct.

Instead, I stored the events in SQLite and used `event_id` as the primary key.
This gives the database responsibility for preventing the same event from
being stored twice.

For this assignment, I felt this was easier to understand and more reliable
than maintaining separate in-memory counters.

## One Thing AI Helped Me Understand

AI helped me understand why duplicate checking should not only be done in
application code.

For example, two requests could arrive at almost the same time with the same
event. Both requests could check the database before either one inserts the
event.

Using `event_id` as the primary key means the database itself enforces the
uniqueness rule.

This helped me understand the importance of database-level protection when
handling concurrent requests.

## Something AI Generated That I Had to Debug

Some of the code suggested during development did not work correctly on the
first attempt.

For example, I initially had an issue where the handler called
`store.InsertEvents(events)`, but the method was not correctly available on
the `Store` type. I fixed the implementation and then ran:

    go fmt ./...
    go test ./...

I also had an issue with the SQLite dependency not being recognised correctly
by Go. I fixed the dependency setup and ran `go mod tidy`.

After that, the project compiled successfully.

## How I Tested the Implementation

I tested the service locally rather than relying only on the generated code.

I checked:

- A valid event is accepted.
- Sending the same event again is treated as a duplicate.
- Invalid events return `400 Bad Request`.
- Campaign statistics return the expected counts.
- The project passes `go test ./...`.
- The code is formatted with `go fmt ./...`.

For example, when I sent the same event twice, the first request returned:

    accepted: 1
    duplicates: 0

and the second request returned:

    accepted: 0
    duplicates: 1

This was one of the main behaviours I wanted to verify because provider
retries are an important part of the assignment.

## Final Note

I used AI quite a lot during the assignment, especially for learning,
troubleshooting, and discussing different approaches.

I did not treat the generated code as final. I changed parts of it when
needed, ran the service locally, tested the API, and made the final
implementation decisions based on my understanding of the requirements.