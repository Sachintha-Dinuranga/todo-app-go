
# Todo App Go

A production-minded RESTful backend for managing personal todos with user accounts, built with Go, Gin, PostgreSQL, JWT authentication, and SQL.


## Demo

<img width="1887" height="852" alt="image" src="https://github.com/user-attachments/assets/50e7beea-267b-4968-91c8-34a383c2857d" />


## Features

- User registration and login — users can create an account and sign in securely.

- JWT authentication — protected routes require a valid token, keeping each user's todos private.

- Create and manage todos — add, view, update, and delete todos with full CRUD support.

- User-scoped todos — every todo belongs to the authenticated user; users only see and modify their own data.

- Input validation — malformed or incomplete requests are rejected with clear, helpful error messages.

- Consistent error responses — every error returns a predictable JSON shape, so clients always know what went wrong.

- Rate limiting — protects the API from abuse by limiting how many requests a client can make in a given time window.

- Database migrations — versioned SQL migrations (up/down) keep the schema reproducible and reversible.

- Containerization — the app and database can be run with Docker for consistent environments.

- Tested — the API is covered by automated tests to ensure reliability


## Tech Stack

- Go - statically typed, compiled language for the backend

- Gin - lightweight web framework for routing and HTTP handling

- PostgreSQL - relational database

- Raw SQL (database/sql + pgx) - explicit, hand-written queries with full control over performance

- JWT (golang-jwt) - stateless authentication for protected endpoints

- Docker - containerization for the API and database

- golang-migrate - versioned database migrations


## Installation

Clone the repository

```bash
    git clone https://github.com/<your-username>/todo-app-go.git
    cd todo-app-go
```
Install dependencies

```bash
    go mod download
```

Setup environment variables

```bash
    DB_HOST=localhost
    DB_PORT=5432
    DB_USER=postgres
    DB_PASSWORD=yourpassword
    DB_NAME=todos_api
    JWT_SECRET=your_jwt_secret
    PORT=8080
```

Create the database

```bash
    createdb todos_api
```

Run database migrations

```bash
    npx prisma migrate dev
```

Start the development server

```bash
    air
```    
## Project structure

```text
todo-app-go/
├── cmd/
│   └── api/
│       └── main.go
├── docker/
│   └── docker-compose.yml
├── internal/
│   ├── config/
│   ├── database/
│   ├── handlers/
│   ├── middleware/
│   ├── models/
│   └── repository/
│       ├── todo_repository.go
│       └── user_repository.go
├── migrations/
│   ├── 000001_create_todos_api_table.up.sql
│   ├── 000001_create_todos_api_table.down.sql
│   ├── 000002_create_users_api_table.up.sql
│   ├── 000002_create_users_api_table.down.sql
│   ├── 000003_add_users_id_to_todos_table.up.sql
│   └── 000003_add_users_id_to_todos_table.down.sql
├── scripts/
├── .air.toml
├── .env
├── .gitignore
├── go.mod
└── README.md
```
## Roadmap

- **Refresh Tokens**: Add refresh token rotation for longer-lived sessions.

- **Pagination & Filtering**: Support pagination, sorting, and filtering on the todos list.

- **Unit Testing**: Expand test coverage with mocked repositories and table-driven tests

## Authors

- [@SachinthaDinuranga](https://github.com/Sachintha-Dinuranga)
