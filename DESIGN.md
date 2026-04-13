# Meeting Room Booking Service - Design Document

## Data Model

The application uses three primary data models (persisted in PostgreSQL):

1. **Room**: Represents a meeting room.
   - `ID` (uint, PK)
   - `Name` (citext, Unique Index): Case-insensitive to ensure names like "Apollo" and "apollo" conflict.
   - `Capacity`, `Floor`, `Amenities` (text array)
   - Timestamps (`CreatedAt`, `UpdatedAt`)

2. **Booking**: Represents a reservation.
   - `ID` (UUID, PK)
   - `RoomID` (uint, FK to Room, Indexed)
   - `Title` (string)
   - `OrganizerEmail` (string)
   - `StartTime`, `EndTime` (timestamp, Indexed)
   - `Status` (varchar: 'confirmed' or 'cancelled')
   - Timestamps

3. **IdempotencyRecord**: Tracks request states for idempotent operations.
   - `IdempotencyKey` (varchar, PK)
   - `OrganizerEmail` (varchar, PK)
   - `BookingID` (UUID, FK, Nullable)
   - `Status` (varchar: 'in_progress' or 'completed')

## How We Enforce No Overlaps

To ensure there are no overlapping confirmed bookings for a specific room, we apply two checks within a single database transaction:
1. **Concurrency Lock**: We acquire a row-level exclusive lock on the specific `Room` record (`SELECT ... FOR UPDATE`). This serializes all concurrent booking attempts for the same room.
2. **Time Range Overlap Query**: While holding the lock, we query existing `confirmed` bookings where the timerange overlaps with the requested bounds (`start_time < requested_end AND end_time > requested_start`). 
If the count of overlapping bookings is > 0, the transaction is aborted and a `409 Conflict` is returned.

## Error Handling Strategy

Errors are wrapped in custom sentinel errors within the repository and service layers (e.g., `ErrConflict`, `ErrValidation`). 
The HTTP handler inspects these sentinel errors using `errors.Is()` and maps them to appropriate HTTP status codes:
- **400 Bad Request**: Validation failures (duration, business hours, cancellation cutoff).
- **404 Not Found**: Unknown room or booking.
- **409 Conflict**: Overlapping bookings or concurrent idempotent requests.
- **500 Internal Server Error**: Unexpected database or server errors.
Responses are consistently formatted as `{"error": "Type", "message": "readable message"}`.

## How Idempotency is Implemented

Idempotency is achieved using an `idempotency_records` table, unique by `(idempotency_key, organizer_email)`.
1. The system attempts to `INSERT ... ON CONFLICT DO NOTHING` a record with status `in_progress`.
2. If the insert is successful, the request proceeds with booking creation and updates the idempotency record to `completed`, attaching the generated `booking_id`.
3. If the insert is skipped (conflict), it fetches the existing record with a `FOR UPDATE` lock.
   - If the status is `in_progress`, it rejects the request with a `409 Conflict` (meaning a concurrent request with the same key is still processing).
   - If the status is `completed`, it returns the already created booking (no-op).

## How Concurrency Issues Are Handled

Concurrency is strictly managed at the database level utilizing PostgreSQL's locking mechanisms:
- **Row-level Locks**: Used heavily (`SELECT FOR UPDATE`). 
  - To prevent overlapping bookings, the `Room` row is locked. Only one transaction can validate overlaps and insert a booking for a specific room at any point in time. 
  - To prevent race conditions with idempotency reads, if an idempotency record exists, we lock it with `FOR UPDATE` to safely read its status without another transaction modifying it out from under us.
This strategy avoids complicated distributed locks (e.g. Redis) and relies on the transactional ACID guarantees of PostgreSQL.

## How Utilization is Calculated

**Formula:**
`UtilizationPercent = total_booked_hours_in_range / total_business_hours_in_range`

**Assumptions & Calculations:**
- Business hours are defined strictly as Monday-Friday, 08:00 - 20:00 (12 hours/day).
- For the denominator, we iterate through the requested `[from, to]` range day-by-day, calculating the exact intersection of the business hours window with the `[from, to]` window to handle edge cases (like a report starting exactly at midday on a Wednesday). Weekends yield 0 hours.
- For the numerator, we query all `confirmed` bookings that overlap with the `[from, to]` interval. We then calculate the intersection of each booking's `[start_time, end_time]` with `[from, to]` so that bookings spanning outside the queried range only contribute the portion that lies strictly within the report timeframe.
