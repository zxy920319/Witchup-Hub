# Calendar recurrence (WU-048, CAL-03)

Entry.Validate checks the rule before AddEntry or ChangeEntry writes a series.
Entry.Expand and the stored CalendarItem.Expand return slots without creating
occurrences or sending reminders. Repeated reads of one revision are independent.
Existing unsupported rules return an error on expansion. No rows are converted.

## Supported rules

Use a single RRULE value, with optional RRULE: prefix. Names and values are
case insensitive. The supported frequencies are DAILY, WEEKLY and MONTHLY.
INTERVAL defaults to 1. INTERVAL and COUNT accept positive 31-bit integers.
The weekday list BYDAY filters days, with Monday starting each week. Monthly
rules also accept signed weekday positions from first through fifth, counting
negative positions from the end. The start must match BYDAY. Without BYDAY,
weekly and monthly rules use the original weekday and day of month respectively.
Missing dates are skipped and do not consume COUNT.

COUNT includes the start and earlier matches outside the requested window.
UNTIL is inclusive. Use a UTC timestamp such as 20260401T083000Z for timed
entries or a date such as 20260401 for all-day entries. COUNT and UNTIL are
mutually exclusive. Duplicate fields, unknown parts and rules longer than
1024 bytes fail validation.

## Windows and time zones

Pass the first civil date at midnight in a UTC container and a number of days
from 1 through 366. DefaultHorizonDays is 30. The end date is exclusive.
COUNT history scans are capped at 36600 days before the window. Uncounted
rules jump directly to the window. Dates are limited to years 1 through 9999.

Slot.Local preserves the original wall fields. For timed entries, ResolvedLocal
and UTC expose the effective local fields and instant. A gap shifts forward by
the actual offset increase. A fold selects the first instant. Subsequent dates
return to the requested wall time. All-day entries preserve the calendar date
and leave UTC zero. Never dispatch a reminder using that zero value.

## Verification and rollback

Run go test ./internal/core/calendar and the [PostgreSQL integration suite](../../adapters/postgres/README.md).
The fixtures cover Dublin gaps and folds, a half-hour gap, leap day, missing
month days, rule rejection and expansion after a database read. Reverting the
binary restores the previous rule validation. This change has no migration.

## Installed calendar create retries

The installed client persists the submitted row, project, session identifier and random RequestID before sending. Review retries the original row after reload. Success clears the matching draft. Sign-out clears local drafts. The server commits the entry and receipt together, replaying 204 within the same workspace, project and owner. Different content under the same key returns 409. Separate keys allow identical events. Legacy unkeyed clients retain their original behavior.
