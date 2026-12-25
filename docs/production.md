# Production

How to put Instant Event online, watch it, and get it back after a failure. The commands run on the server, in
the folder of the project.

## What runs

```mermaid
flowchart LR
    I[Internet] -->|80, 443| C[Caddy]
    C -->|/api/*| A[Go API]
    C -->|everything else| W[Next.js]
    W --> A
    A --> D[(PostgreSQL, Redis, storage)]
    K[Worker] --> D
    K -->|STARTTLS| M[Your mail server]
    P[Prometheus, optional] -.-> A
    P -.-> K
```

`scripts/production.sh` runs Docker Compose with `docker-compose.yml` and `compose.production.yml`. Compared with
development:

- Only Caddy is reachable. It gets and renews the certificate, redirects HTTP to HTTPS and compresses answers.
- PostgreSQL, Redis and the storage are on a network without access to the internet, which Next.js cannot reach.
- Our own containers have no Linux privileges. The API and the worker cannot write to their file system.
- Mailpit and Swagger are off. The application refuses to start without HTTPS or with unencrypted email.

This is one server. A restart of it interrupts the service, and so does an update, for a few seconds.

## Before the first start

You need:

1. A Linux server with Docker and Compose 2.24 or later. 2 CPUs and 4 GB of memory are a reasonable start.
2. A domain whose `A` record points to the server, with ports 80 and 443 open. Do not add an `AAAA` record unless
   IPv6 is enabled in Docker: visitors would otherwise all seem to have the same address and share their limits.
3. An SMTP account that accepts STARTTLS, and SPF, DKIM and DMARC records for the domain of the sender.
   Without them, tickets end up in spam.

```sh
./scripts/init-env.sh .env.production   # random secrets
nano .env.production                    # domain, contact address, SMTP
./scripts/production.sh up -d --build --wait
```

Register in the application, confirm the address, then give yourself the administration:

```sh
./scripts/production.sh run --rm --no-deps migrate /app/cli superadmin grant you@example.tn
```

Do not run these commands through `make`: it exports the development variables of `.env`, which would win.

### Checklist

- [ ] **`.env.production` is stored in a password manager.** Without `APP_SECRET`, no ticket already sent works.
- [ ] A backup was made, copied elsewhere and **restored once** on another machine.
- [ ] Somebody receives the alerts, and an external service checks the home page.
- [ ] A test registration arrives in Gmail and Outlook inboxes, not in spam.
- [ ] A ticket was scanned with a real phone, over HTTPS.
- [ ] The limits and prices of the plans are yours. The seeded ones are only starting values: `/admin/plans`.
- [ ] The support address is set: `/admin/settings`.
- [ ] Legal texts are ready. The application has **no privacy policy, terms or legal notice page**. It stores names,
      email addresses and phone numbers of participants, so check your duties under the Tunisian law on personal
      data, including towards the INPDP, with a lawyer.

## Update

```sh
./scripts/backup.sh
git pull
./scripts/production.sh up -d --build --wait
```

Migrations run before the new version starts. To go back, check out the previous version and run the last command
again. If the update added files to `backend/migrations`, the old version does not know the new database: run
`./scripts/production.sh build` and then restore the backup instead.

Images of PostgreSQL, Redis, Caddy and the base systems receive security fixes. Once a month:

```sh
./scripts/production.sh build --pull && ./scripts/production.sh pull --ignore-buildable
./scripts/production.sh up -d --wait
```

A new major version of PostgreSQL cannot read the files of the previous one. Stay on 18 until you plan a move
through a backup.

## Backups

```sh
./scripts/backup.sh       # writes backups/2027-01-31T020000Z
```

Each folder has the database, the uploaded images and checksums. The script fails if what it wrote cannot be read.
Backups older than 14 days are deleted. `KEEP_DAYS` and `BACKUP_DIR` change that. Run it every night with cron:

```
0 2 * * * cd /opt/instantevent && ./scripts/backup.sh >> /var/log/instantevent-backup.log 2>&1
```

- **Copy the folders to another place**, encrypted, for example with restic or rclone. A backup on the same server
  does not survive the loss of the server. They contain personal data.
- With one backup a night, you can lose up to a day of registrations. If that is too much, run it more often. A
  loss of minutes at most needs a managed PostgreSQL or WAL archiving, which are not set up here.
- `APP_SECRET` is not in the backup, on purpose. Redis is not either: it holds counters and queued emails about
  accounts, which people can ask for again. Confirmations of bookings are in PostgreSQL.

### Restore

```sh
./scripts/restore.sh backups/2027-01-31T020000Z
```

It checks the backup, asks for confirmation, and restores next to the current database before switching, so a bad
backup changes nothing. The application stops for a few seconds during the switch. The previous database is kept
as `instantevent_before_<time>`. Once you have checked the result, delete it:

```sh
./scripts/production.sh exec postgres dropdb -U instantevent instantevent_before_20270131090000
```

On a new server, first create `.env.production` with **the same `APP_SECRET`**, start the application, then
restore.

## Monitoring

```sh
./scripts/production.sh --profile monitoring up -d     # adds Prometheus
ssh -L 9090:127.0.0.1:9090 server                      # then open http://localhost:9090
```

| Alert | What to do |
|---|---|
| ServiceDown | `./scripts/production.sh ps`, then `logs --tail 200 api worker` |
| ServerErrors | Look for `"level":"ERROR"` in the logs of the API. `request_id` is also in the answer that the user received |
| SlowRequests, DatabasePoolFull | See Capacity |
| EmailsLate | Read the logs of the worker, then check the mail server. Emails wait up to a day and leave by themselves |
| EmailsLost | The addresses are probably wrong: `last_error` in the table `notifications` |
| JobsFail | Read the logs of the worker |

**Alerts are only displayed.** To receive them, connect an Alertmanager in `deploy/prometheus.yml`. Prometheus also
runs on the server it watches, so use an external service to check that the site answers.

The logs are JSON, without names, email addresses or tokens, but with IP addresses. Docker keeps 50 MB per
container.

## Capacity

Measured on a laptop (10 cores, 8 GB for Docker) with everything on it, including the load generator, through Caddy
and HTTPS, with 5,000 events, 209,000 bookings and 309,000 tickets. Your server will differ. Measure again with your
own data before a very large event.

| Test, 8 seconds each | Per second | 95% answered within |
|---|---|---|
| Event page, 30 visitors | 183 | 222 ms |
| Event through the API, 30 clients | 2,845 | 18 ms |
| Search in the public list, 20 clients | 884 | 39 ms |
| Bookings of one single event, 50 clients | 461 | 211 ms |

All 3,725 bookings were counted exactly, and all their emails were sent. In an earlier run, 48 places were left for
50 competing clients: 48 were sold. An event with 12,775 tickets shows its statistics in 22 ms and exports in 0.1 s.

- **Event pages** are the first limit. Next.js uses one core per process. With `up -d --scale web=3`, Caddy finds the
  copies through Docker, but it was not tested.
- **Bookings of one event** run one after the other, on purpose. Bookings of different events do not wait for each
  other.
- `DATABASE_MAX_OPEN_CONNS` is 20 per process. PostgreSQL accepts 100 in total.

### Limits per visitor

| Limit | Per | Reason |
|---|---|---|
| 600 requests a minute | IP address | General |
| 60 bookings a minute | IP address | |
| 60 sign-ins, registrations and similar per 15 minutes | IP address | Guessing passwords |
| 10 sign-ins per 15 minutes | Account | Guessing passwords |
| 20 bookings an hour | Email address | Stops anyone from flooding somebody with confirmations |

People behind the same connection share an address, for example in a school. If 60 bookings a minute from one room is
too few for you, change `bookingLimit` in `backend/internal/app/app.go`.

## Other providers

- **Storage:** set `S3_ENDPOINT`, `S3_REGION`, `S3_USE_TLS=true` and its keys. The local storage container still
  starts, unused. Move the existing images with `cli files export` and `cli files import`.
- **Managed PostgreSQL:** the address is fixed in `docker-compose.yml`. Override `DATABASE_URL` in a file of your own
  and name it in `EXTRA_FILE`. The scripts for backups only know the local database.

## Not included

- High availability, updates without interruption, and point-in-time recovery.
- Automatic deletion of the data of participants after an event, and a tool for access or deletion requests. Until
  then, answer them by hand.
- Two-factor authentication, also for Super Admins. Use long, unique passwords.
- An independent penetration test.
