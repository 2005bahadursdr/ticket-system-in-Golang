# Ticket System Backend

This is a simple backend service for a ticket system built with Go.

## Features
- JWT Authentication
- Passwords stored as bcrypt hashes
- Users can only view and update their own tickets
- Ticket status flow: `open` -> `in_progress` -> `closed`
- Uses SQLite for persistence (no external database server required)
- Dockerized for easy deployment

## Local Run

### Prerequisites
- Docker or Go 1.22+

### Running with Docker

To build and run the application using Docker:

```bash
docker build -t ticket-system .
docker run -p 8080:8080 ticket-system
```

Check the health endpoint to verify the service is running:
```bash
curl http://localhost:8080/health
```

### Running without Docker

```bash
go run main.go
```

## Deployment URL

*(Fill in your deployment URL here after deploying to a platform like Render or Fly.io)*
Deployment URL: `https://...`

## Assumptions & Design Decisions
1. **Database**: Used `modernc.org/sqlite`, a pure Go SQLite driver, to avoid CGO dependencies. This makes the Dockerfile simpler and supports cross-platform compilation effortlessly.
2. **Routing**: Utilized the standard `net/http` router which in Go 1.22 natively supports method-based routing and path wildcards (e.g., `GET /tickets/{id}`).
3. **Status Flow**: The status can be updated to `open`, `in_progress`, or `closed`. However, if the current status is `closed`, it will reject any further updates as per the requirement.

## API Documentation

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/health` | Health check | No |
| POST | `/auth/register` | Register user | No |
| POST | `/auth/login` | Login and return JWT | No |
| POST | `/tickets` | Create ticket | Yes |
| GET | `/tickets` | List logged-in user tickets | Yes |
| GET | `/tickets/{id}` | Get own ticket by ID | Yes |
| PATCH| `/tickets/{id}/status`| Update own ticket status | Yes |

*Note: For protected endpoints, include the header `Authorization: Bearer <token>`.*
