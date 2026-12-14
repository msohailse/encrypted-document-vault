# Encrypted Document Vault with Sharing Control

Once you email someone a copy of your passport or payslip, you can't take it back. This project lets you share such documents through a link you stay in control of: it is watermarked, it is only viewable for a limited time, you can see who is looking at it, and you can revoke it while they are.

I built it for the Distributed Systems course at the University of Florence.

**[Watch the demo](https://youtu.be/0133H3u1IlU)**

## What it does

- Files are encrypted before they are written to disk (AES-256 in CFB mode, a key per user, a random IV per file).
- You can put one or several documents behind a single share link.
- You choose how long a viewer has. The window starts when they open the link, and once it closes the same visitor (IP address and browser fingerprint) is not let back in.
- Shared images are stamped with your watermark text. PDFs get it as a text annotation.
- You see viewers arrive and leave in real time (see the note on multiple instances below).
- Deleting a share cuts off open viewers immediately, whichever backend instance they are connected to.
- The viewer page blocks right-click and the usual developer tools shortcuts.

## How it works

```mermaid
flowchart LR
    U[Angular app] -->|REST and WebSocket| N[Nginx load balancer]
    N --> B1[Go API 1]
    N --> B2[Go API 2]
    N --> B3[Go API 3]
    B1 & B2 & B3 --> M[(MongoDB)]
    B1 & B2 & B3 --> V[(Encrypted vault on disk)]
    B1 & B2 & B3 <-->|fanout exchange| R[RabbitMQ]
```

Each API instance only knows about the WebSocket connections it holds itself. When a share is deleted, the instance that handled the request publishes an event to a RabbitMQ fanout exchange, every instance consumes it, and each one tells its own connected viewers. Logins are JWTs in an HTTP-only cookie, so any instance can serve any request.

Only deletions go through the broker so far. A "someone is viewing" notice reaches the owner only if owner and viewer are connected to the same instance, so run a single instance if you want to try that feature.

## Stack

| Part | Technology |
| --- | --- |
| Backend | Go, Gin, gorilla/websocket, generic repository pattern |
| Frontend | Angular 20, Bootstrap, FingerprintJS |
| Data | MongoDB 7 |
| Messaging | RabbitMQ |
| Running it | Docker Compose, Nginx |

## Running it locally

You need Docker with Compose.

1. Create `encrypted-document-vault-backend/.env` (it is not in the repository):

   ```
   MONGO_URI=mongodb://<mongo-user>:<mongo-password>@mongo:27017/?authSource=admin
   MONGO_DB=vault
   PORT=8080
   RABBITMQ_URL=amqp://<rabbit-user>:<rabbit-password>@rabbitmq:5672/
   RABBITMQ_EXCHANGE=share_events
   JWT_SECRET=<a long random string>
   ```

   The user names and passwords must match the ones in `.env_root`.

2. Point the frontend at your machine. In `encrypted-document-vault-frontend/src/environments/`, set this in both `environment.ts` and `environment.prod.ts`:

   ```ts
   apiBaseUrl: 'http://localhost:8080/api',
   wsBaseUrl: 'ws://localhost:8080/ws',
   ```

3. Start everything:

   ```bash
   docker compose --env-file .env_root up --build
   ```

4. Open <http://localhost:4200>. The API is behind Nginx on <http://localhost:8080>, and the RabbitMQ management UI is on <http://localhost:15672>.

That starts three API instances. For a single one, use `docker compose -f docker-compose-single.yml --env-file .env_root up --build`.

## Tests

```bash
cd encrypted-document-vault-backend
./tests/run_tests.sh
```

The repository tests need MongoDB on `localhost:27017` without authentication and are skipped if they can't reach it. The encryption tests need nothing else.

## Project layout

```
encrypted-document-vault-backend/    Go API: controllers, repositories, services, WebSocket manager
encrypted-document-vault-frontend/   Angular app: upload, share, view
docker-compose.yml                   three API instances, Nginx, MongoDB, RabbitMQ
nginx.conf                           load balancer
raw_data/                            sample documents for trying it out
```

The full project report is in [`documentation.tex`](encrypted-document-vault-backend/documentation.tex).

## Limits

This is a course project and has not been hardened for production, so please don't put real documents in it. Encryption happens on the server, which also stores the keys, so it is not end-to-end. The protections in the browser discourage copying but can't prevent a screenshot.
