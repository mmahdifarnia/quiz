 # Mirror-Map GraphQL API

A Go Fiber application with GraphQL API service for managing todos backed by MongoDB.

## Features

- GraphQL API
- Todo CRUD operations
- Built with Go Fiber
- MongoDB integration
- CORS enabled

## Prerequisites

- Go 1.16 or higher
- MongoDB instance running (locally or remote)

## Installation

1. Clone the repository
```bash
git clone https://github.com/yourusername/mirror-map.git
cd mirror-map
```

2. Install dependencies
```bash
go mod download
```

3. Configure MongoDB connection
By default, the application connects to MongoDB at `mongodb://localhost:27017`. If your MongoDB instance is running elsewhere, modify the connection string in `database/mongodb.go`.

4. Run the application
```bash
go run main.go
```

The server will start at `http://localhost:3000`

## GraphQL API Usage

The GraphQL endpoint is available at `http://localhost:3000/graphql`

### Example Queries

1. Get all todos:
```graphql
query {
  todos {
    id
    title
    description
    completed
    createdAt
    updatedAt
  }
}
```

2. Get a specific todo:
```graphql
query {
  todo(id: "64a1b2c3d4e5f6g7h8i9j0") {
    id
    title
    description
    completed
    createdAt
    updatedAt
  }
}
```

### Example Mutations

1. Create a new todo:
```graphql
mutation {
  createTodo(title: "New Task", description: "Task description") {
    id
    title
    description
    completed
    createdAt
    updatedAt
  }
}
```

2. Update a todo:
```graphql
mutation {
  updateTodo(
    id: "64a1b2c3d4e5f6g7h8i9j0", 
    title: "Updated Task", 
    completed: true
  ) {
    id
    title
    description
    completed
    createdAt
    updatedAt
  }
}
```

3. Delete a todo:
```graphql
mutation {
  deleteTodo(id: "64a1b2c3d4e5f6g7h8i9j0")
}
```

## MongoDB Schema

The application uses the following MongoDB schema for todos:

```json
{
  "_id": ObjectId,
  "title": String,
  "description": String,
  "completed": Boolean,
  "created_at": DateTime,
  "updated_at": DateTime
}
```

## Health Check

A health check endpoint is available at `http://localhost:3000/health`

## License

MIT