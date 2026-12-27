# Short links for receipts

Makes a long address short, and sends whoever opens the short one on to the long one.

## Numbers

| | Now, 2,000 shops | One small server can do |
| --- | --- | --- |
| links made, busiest hour | 15 per second | 5,000 per second |
| links opened, busiest hour | 9 per second | 12,000 per second |
| a promotion, 100,000 people in five minutes | 330 per second | 12,000 per second |
| links after a year | 131 million, 21 GB | |

## What may go wrong, and what may not

- A link never goes to the receipt of somebody else. So codes are random, ten letters, and unique in the database.
- If we said that a link was made, it exists. So it is in the database before we answer.
- The number of visits may be one second behind, and lose the last second if a server falls over.
- A changed link may show the old address for one minute.

## Design

- Two servers with the same program, behind Caddy. Each remembers the 10,000 links that were opened last.
- One PostgreSQL database, with a copy in another building. Every night a backup, and every month we put one back.
- New links are checked later: the job is in the same database.

## If something is gone

| What | What the visitor notices |
| --- | --- |
| one of the servers | nothing |
| the database | opening links that were busy still works for a minute, everything else fails. The copy takes over by hand, in about ten minutes |
| the service that checks addresses | nothing. Jobs wait, and are tried again less and less often |
| Caddy | everything is down. Accepted for now |

## Not now

| What | Look at it again when |
| --- | --- |
| a separate cache | the database is busier than half of what it can do |
| dividing the data | the disk of one machine is too small, not before 1 TB |
| the copy takes over by itself | ten minutes of standing still costs more than a third machine |
