# GoTodo API

A RESTful API for managing todos built with Go, Gin, and PostgreSQL.

## Project Structure

```
gotodo/
├── main.go                 # Application entry point
├── database/              # Database connection setup
│   └── database.go
├── models/                # Data models
│   └── models.go
├── repository/            # Data access layer
│   └── todo_repository.go
├── handlers/              # HTTP request handlers
│   └── todo_handler.go
├── routes/                # Route definitions
│   └── routes.go
├── go.mod
└── go.sum
```

## Architecture

- **Models**: Define data structures (Todo)
- **Repository**: Handle database operations (CRUD)
- **Handlers**: Process HTTP requests and responses
- **Routes**: Define API endpoints and wire everything together
- **Database**: Manage database connection

## API Endpoints

### Health Check

- `GET /ping` - Check if the API is running

### Todo Routes

Base path: `/api/v1`

- `GET /api/v1/todos` - Get all todos
- `GET /api/v1/todos/:id` - Get a specific todo by ID
- `POST /api/v1/todos` - Create a new todo
- `PUT /api/v1/todos/:id` - Update an existing todo
- `DELETE /api/v1/todos/:id` - Delete a todo

## Request Examples

### Create a Todo

```bash
curl -X POST http://localhost:8080/api/v1/todos \
  -H "Content-Type: application/json" \
  -d '{"title": "Learn Go", "completed": false}'
```

### Get All Todos

```bash
curl http://localhost:8080/api/v1/todos
```

### Get a Specific Todo

```bash
curl http://localhost:8080/api/v1/todos/1
```

### Update a Todo

```bash
curl -X PUT http://localhost:8080/api/v1/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"title": "Learn Go Advanced", "completed": true}'
```

### Delete a Todo

```bash
curl -X DELETE http://localhost:8080/api/v1/todos/1
```

## Setup

1. Rename `.env-example` into `.env` and change your credentials

2. Run the application:

```bash
go run main.go
```

## Adding New Routes

To add new routes (e.g., for users, projects, etc.):

1. Create a new model in `models/`
2. Create a repository in `repository/`
3. Create handlers in `handlers/`
4. Register routes in `routes/routes.go`

Example for adding a new entity:

```go
// In routes/routes.go
userRepo := repository.NewUserRepository(db)
userHandler := handlers.NewUserHandler(userRepo)

users := v1.Group("/users")
{
    users.GET("", userHandler.GetAllUsers)
    users.POST("", userHandler.CreateUser)
    // ... more routes
}
```
