# Campaign Events — Engineering Notes

## Part 1 — Read and think first

### My understanding of the problem

Relay receives delivery events from third-party providers for marketing
messages sent on behalf of its clients.

The service needs to:

- receive events through `POST /events`
- avoid counting the same event more than once when providers retry
- handle events arriving late or out of order
- provide campaign-level statistics through
  `GET /campaigns/{campaign_id}/stats`
- keep the implementation simple enough for the current traffic of a few
  thousand events per day

The four event types are:

- sent
- delivered
- opened
- clicked

I am treating the provider's `event_id` as the identity of an event.

### Assumptions

- `event_id` is globally unique for an event.
- A duplicate event has the same `event_id`, even if the request containing it
  arrives again later.
- The four event types are the only supported event types.
- `timestamp` represents when the event happened at the provider, not when Relay
  received it.
- Events do not need to be processed in timestamp order.
- A campaign can receive events for the same contact at different times.
- A batch containing an invalid event should not partially write the valid
  events in that batch.
- For the current scale, SQLite is sufficient and keeps the implementation
  simple.
- Campaign statistics are calculated from accepted unique events.

### Ambiguities I noticed

- The brief does not explicitly define whether `event_id` is globally unique
  or only unique within a provider.
- It does not define what should happen if the same `event_id` is received with
  different event data.
- It does not explicitly define whether an opened event should imply that the
  message was delivered.
- It does not define whether a contact can have multiple opened or clicked
  events and whether all of them should count.
- It does not define a maximum batch size.
- It does not define authentication or provider identification.
- It does not define whether old events can be corrected or deleted.
- It does not define whether statistics need to be eventually consistent or
  immediately consistent.
- It does not define pagination details for the optional events endpoint.

### Questions I would ask the PM

1. Is `event_id` guaranteed to be globally unique?
2. If the same `event_id` arrives with different payload data, which version
   should we trust?
3. Does "opened" mean number of open events or number of unique contacts who
   opened?
4. Does "clicked" mean number of click events or unique contacts who clicked?
5. Can providers send events for campaigns that Relay does not know about yet?
6. What batch size should the API support?
7. How long do we need to retain raw events?
8. Are there any authentication requirements between providers and Relay?
9. How fresh do campaign statistics need to be?
10. Do we need to support corrections or provider event deletions?

### What I will prioritise

Given the time limit, I would prioritise:

1. Correct event validation and duplicate handling.
2. Atomic handling of event batches.
3. Reliable storage of raw events.
4. Correct campaign statistics.
5. Tests around duplicate events, invalid batches, late/out-of-order events,
   and concurrent requests.
6. Clear documentation and run instructions.

I would leave optional features such as a recent-events endpoint and UI until
the required behaviour is solid.

---

## Part 4 — Scale memo

If the system grows from a few thousand events per day to around 100 million
events per day, I would not expect the current implementation to scale as-is.

### What breaks first

The first issue would be SQLite becoming the main bottleneck.

At 100 million events per day, the database would grow very quickly. Queries
that calculate campaign statistics directly from the events table would also
become increasingly expensive.

SQLite is useful for the current assignment because it keeps the service
simple, but I would not use it as the primary production store at that scale.

### What I would change

I would change the system gradually:

1. Measure the current system and identify the actual bottlenecks.
2. Move event storage to a database designed for higher write volume.
3. Introduce a queue when the ingestion rate requires it.
4. Keep raw events as the source of truth.
5. Maintain campaign-level aggregates so the stats API does not scan all raw
   events for every request.
6. Add indexes and partitioning based on actual access patterns.
7. Add monitoring and reconciliation for aggregate correctness.

### Would the API contract change?

I would try to keep the API contract the same.

The dashboard still needs:

- sent
- delivered
- opened
- clicked

The implementation behind the API can change without requiring the dashboard
to change.

### Would the storage design change?

Yes.

I would move away from SQLite to a production database/storage system that can
handle the write volume and concurrent access.

I would also separate raw event storage from aggregated campaign statistics.

Raw events would be retained for audit and debugging, while the stats API would
read from precomputed aggregates.

### Would I introduce a queue?

Yes, once the traffic justified it.

The webhook could validate the request and durably enqueue the events so that it
can respond quickly. Workers could then process the events and update campaign
aggregates.

The downside is additional complexity. We would have to handle queue retries,
duplicate processing, worker failures, backlog, processing lag, and eventual
consistency.

### Where can duplicates sneak in?

Duplicates can appear at several stages:

- providers can retry the same event
- the same event can be delivered to multiple workers
- a worker can update a counter and then fail before acknowledging the message
- a queue can redeliver a message after a timeout

Therefore, deduplication should not depend only on the webhook layer.

I would keep `event_id` unique and make aggregate processing idempotent as well.

### How would I keep counters trustworthy?

I would treat raw events as the source of truth.

Event processing should be idempotent, and database transactions should be
used where possible so that recording an event and updating its aggregate do
not leave the system in an inconsistent state.

I would also run periodic reconciliation jobs that compare aggregates against
raw event data for selected campaigns or time ranges.

### What would I monitor?

At minimum:

- events received
- rejected events
- duplicate events
- processing latency
- queue depth and processing lag
- database write latency
- stats API latency
- error rates
- worker failures
- aggregate/reconciliation mismatches

### What I would deliberately not solve yet

I would not introduce Kafka, sharding, multiple databases, or a complex event
processing platform before the traffic required it.

For the current few-thousand-events-per-day workload, the simpler SQLite
implementation is easier to understand and maintain.

---

## Part 5 — The angry marketer

At 10:00 the dashboard shows:

- Sent: 1,000,000
- Delivered: 970,000
- Opened: 250,000
- Clicked: 20,000

At 10:30 it shows:

- Sent: 1,000,000
- Delivered: 975,000
- Opened: 248,000
- Clicked: 20,000

I would not immediately assume that the dashboard is broken.

### Possible explanations

- Events can arrive late, so the data available at 10:00 may not be the same as
  the data available at 10:30.
- The system may be using an eventually consistent aggregate.
- A background aggregation or reconciliation process may have corrected an
  earlier value.
- There may be a difference in the way opened events are counted.
- Provider events may have been replayed or corrected.
- There could be a deduplication problem.
- The dashboard could be displaying stale or cached data.
- The stats API could be reading from a different snapshot of the data.
- There could be an actual bug in the aggregation logic.

### What I would check first

I would first compare the raw events with the statistics returned by the API.

I would specifically check whether events were added, corrected, removed, or
deduplicated between the two observations.

Then I would check application logs and metrics around the 30-minute period for
ingestion or processing failures.

### How I would decide if this is a bug

I would reproduce the statistics from the underlying event data.

If the raw events support 248,000 opened events and the API also returns 248,000,
then the API may be behaving correctly and the earlier number may have been
based on incomplete or later-corrected data.

If the raw events support 250,000 but the API returns 248,000, I would
investigate the aggregation or deduplication logic.

If the API returns the correct number but the dashboard displays something
different, I would investigate the dashboard or caching layer.

### Is the delivered number rising suspicious?

No.

The delivered number increasing is expected because events can arrive late and
out of order. A delivery event that happened earlier can reach Relay after the
10:00 dashboard request.

As long as the same event is not counted more than once, the delivered count
increasing is normal.

The opened count decreasing is more interesting. With a simple cumulative count
of accepted events, adding new events should not normally make the count go
down. That would make me investigate whether there are corrections,
reconciliation, different snapshots, or a counting bug.

---

## What I completed / what I intentionally skipped

### Completed

- Implemented the Go HTTP service.
- Added SQLite persistence.
- Implemented `POST /events`.
- Added event validation.
- Added duplicate detection using `event_id`.
- Made event batch insertion transactional.
- Implemented campaign statistics.
- Tested successful event insertion.
- Tested duplicate event submission.
- Tested invalid event handling.
- Tested that a failed batch does not partially insert its events.
- Added the required reasoning for scaling and the marketer scenario.

### Intentionally skipped

- The optional `GET /campaigns/{campaign_id}/events` endpoint.
- Frontend/UI, because the assignment says it is optional and provides no extra
  credit.
- Deployment, Kubernetes, cloud infrastructure, and authentication, because
  the assignment explicitly says they are unnecessary.
- The supplied debugging exercise could not be completed because the
  `debugging/` files referenced by the assignment were not included in the
  materials provided to me.
- Validation against the referenced `starter/seed/events.json` could not be
  performed for the same reason.

I prioritised the required API behaviour and correctness over optional features.

---

## If I had another day

I would:

1. Add more automated tests, especially concurrent requests and larger batches.
2. Add the optional campaign events endpoint with pagination.
3. Improve error responses so clients receive structured error information.
4. Add more detailed request logging and metrics.
5. Add integration tests that exercise the service through HTTP.
6. Revisit the statistics model after clarifying whether opened/clicked means
   total events or unique contacts.
7. Run the supplied seed and debugging exercises if those files were available.