# Mirror-Map GraphQL API

A Go Fiber application with a GraphQL API service for managing archetypes, quizzes, and files, backed by MongoDB and MinIO (object storage).

## Project Structure

```
.
├── main.go                  # Application entry point
├── database/                # MongoDB connection, models, config, and seeds
│   ├── connection.go        # MongoDB connection logic
│   ├── config/              # Configuration loading (env)
│   ├── models/              # MongoDB models (Archetype, Quiz, File)
│   └── seeds/               # Seed scripts for initial data
├── graphql/                 # GraphQL server, schema, and resolvers
│   ├── server.go            # GraphQL server setup
│   └── graph/               # Schema, resolvers, and models
├── service/                 # Business logic/services
├── object-storage/          # MinIO (object storage) integration
│   └── minio.go             # MinIO client setup
├── Dockerfile               # Dockerfile for the app
└── README.md                # This file
```

## Prerequisites

- Go 1.16 or higher
- MongoDB instance running (locally or remote)
- MinIO instance for object storage (optional, for file uploads)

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

- Create a `.env` file in the `database/` directory with the following variables:
  ```env
  MONGODB_URI=mongodb://localhost:27017
  MONGODB_NAME=mirror_map
  ```
- The application loads this file automatically.

4. (Optional) Configure MinIO for object storage

- You can use the provided `object-storage/docker.obj.compose.yml` to run MinIO locally:
  ```bash
  cd object-storage
  docker compose -f docker.obj.compose.yml up -d
  ```
- Set the following environment variables for MinIO in your deployment environment:
  ```env
  MINIO_ENDPOINT=localhost:9000
  MINIO_ACCESS_KEY=minioadmin
  MINIO_SECRET_KEY=minioadmin123
  MINIO_USE_SSL=false
  ```

5. Run the application

```bash
go run main.go
```

The server will start at `http://localhost:3000`

## GraphQL API Usage

The GraphQL endpoint is available at `http://localhost:3000/graphql`
A playground is available at `http://localhost:3000/playground`

### Example Queries

1. Get all archetypes:

```graphql
query {
  archetypes {
    id
    name
    title
    function
    astrology
    psychicGift
    shadow
    mantra
    description
    position
    createdAt
    updatedAt
    files {
      id
      filename
      path
      mimeType
      size
      createdAt
      updatedAt
    }
  }
}
```

2. Get a specific archetype:

```graphql
query {
  archetype(id: "<archetype_id>") {
    id
    name
    title
    ...
  }
}
```

3. Get a quiz:

```graphql
query {
  quiz {
    id
    userId
    questions {
      question
      answers {
        text
        archetype
      }
    }
    archetypes {
      name
      score
      description
    }
    createdAt
    updatedAt
  }
}
```

### Example Mutations

1. Create a new archetype:

```graphql
mutation {
  createArchetype(input: {
    name: "Hero"
    title: "The Hero"
    function: "To prove worth through courageous acts"
    astrology: "Aries"
    psychicGift: "Courage"
    shadow: "Arrogance"
    mantra: "I will overcome"
    description: "The Hero archetype..."
    position: 1
  }) {
    id
    name
    ...
  }
}
```

2. Update an archetype:

```graphql
mutation {
  updateArchetype(input: {
    id: "<archetype_id>"
    title: "Updated Title"
    ...
  }) {
    id
    name
    ...
  }
}
```

3. Delete an archetype:

```graphql
mutation {
  deleteArchetype(id: "<archetype_id>")
}
```

## MongoDB Schema

The application uses the following MongoDB schema for archetypes, quizzes, and files (see `database/models/`):

- **Archetype**
- **Quiz**
- **File**

## Object Storage (MinIO)

- MinIO is used for file uploads and storage.
- See `object-storage/minio.go` for client setup.
- Use the provided Docker Compose file to run MinIO locally.

## Health Check

A health check endpoint is available at `http://localhost:3000/health`

## License

MIT
