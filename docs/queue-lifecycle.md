# Queue lifecycle and business rules

## States

| State | Meaning |
|-------|---------|
| `waiting` | Customer checked in, waiting to be called |
| `called` | Barber has called the customer; service not yet started |
| `in_progress` | Service is actively being performed |
| `completed` | Service finished; terminal |
| `cancelled` | Entry cancelled before service; terminal |
| `no_show` | Customer did not arrive; terminal, capacity released without history |

## Permitted transition matrix

| From → To | Permitted? | Rule |
|-----------|------------|------|
| `waiting` → `called` | Yes | Barber assignment; exactly one winner under concurrency |
| `waiting` → `cancelled` | Yes | Customer or staff cancellation |
| `waiting` → `no_show` | Yes | No-show handling |
| `called` → `in_progress` | Yes | Service start; only a called entry with an eligible barber |
| `called` → `cancelled` | Yes | Cancellation before service starts |
| `called` → `no_show` | Yes | No-show handling |
| `in_progress` → `completed` | Yes | Service completion; atomically finish session and release barber |
| `in_progress` → `cancelled` | No | An in-progress service must be completed, not cancelled |
| Any → `waiting` | No | States advance forward only |
| Any terminal → Any | No | Terminal states (`completed`, `cancelled`, `no_show`) are final |

## Requeue ordering

- Requeue applies to cancellations where the customer retains queue eligibility.
- A requeued entry re-enters the waiting state at the back of the queue according to the FIFO ordering rule.
- Position is recalculated using the deterministic timestamp tie-breaker; earlier check-in times rank ahead of later ones.
- Requeue ordering preserves relative order among requeued entries by their original check-in time where documented.

## No-show rules

- A no-show releases assigned barber capacity immediately.
- A no-show does **not** create a completed service history record.
- No-show is a terminal state; no further transitions are permitted.
- No-show handling is triggered only after the barber has been assigned (called) and the customer has not arrived within the shop-defined grace period.

## Duplicate active-entry prevention

- At most one active (`waiting`, `called`, `in_progress`) entry per customer per shop.
- Enforced by the `queue_entries_active_entry_unique` exclusion constraint on the check-in window.
- Duplicate check-in attempts against the active-entry constraint are rejected.

## Position calculation

- Queue ordering is FIFO by `checked_in_at` with a deterministic timestamp tie-breaker.
- Position excludes terminal entries from active results.
- Position is recalculated after cancellation and requeue.

## Business rules summary

- Service price and duration are captured at entry time, insulated from later catalog changes.
- Only called entries with an eligible barber may transition to `in_progress`.
- Service completion atomically finishes the session and releases the barber.
- Concurrency: competing next-customer assignment calls resolve to exactly one winner per entry.
