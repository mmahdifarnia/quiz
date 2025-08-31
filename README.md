# Archetype Microservice

Welcome to the Archetype Microservice! This project is designed to explore and define personal identity through a unique framework of archetypes and modes. Using gRPC for API interactions and MongoDB for data storage, this microservice provides tools for users to engage with quizzes, explore different aspects of their personality, and understand their relational and symbolic patterns.

## Overview

The Archetype Microservice allows users to:

- Discover their personal archetypes through interactive quizzes.
- Explore detailed descriptions of different modes (Primary, Supporting, Shadow) associated with each archetype.
- Reflect on their identity and personal growth through symbolic tasks and astrological insights.

## Getting Started

### Prerequisites

- Go (Golang) - for running the server and generating gRPC code.
- MongoDB - for storing archetype, mode, and quiz data.

### Installation

1. **Clone the Repository**

   ```bash
   git clone https://gitlab.testiny.ir/mirror-map/backend/archetype_ms-service.git
   cd archetype
   ```

2. **Set Up MongoDB**
   Ensure MongoDB is installed and running on your system. You can configure the connection settings in the project as needed.

3. **Install Dependencies**

   ```bash
   go mod tidy
   ```

4. **Generate gRPC Code**
   This project uses `protoc` to generate gRPC server code from `.proto` file definitions.

   ```bash
   protoc --go_out=. --go-grpc_out=. grpc/protobuf/archetype_pb/archetype_ms.proto
   ```

5. **Seed the Database**
   Run the seed scripts to populate MongoDB with initial archetype, mode, and quiz data if available.

   ```bash
   # Placeholder for seeding command
   go run seeds/main.go
   ```

6. **Run the Server**
   Start the gRPC server to handle API requests.

   ```bash
   go run Archetype/main.go
   ```

   The server will typically run on `localhost:50051` unless configured otherwise.

## Project Structure

- **grpc/**: Contains gRPC service definitions and generated code.
  - **protobuf/archetype_pb/**: Defines the gRPC service and message structures used in the application.
- **rpc/**: Contains the logic for handling gRPC requests and responses.
- **seeds/**: Scripts to populate the database with initial data for archetypes, modes, and quizzes.

## Key Features

- **Archetypes**: Core identity patterns such as Mirror, Map, Collectivephile, and more. Each archetype represents a unique way of understanding and interacting with the world.
- **Modes**: Different expressions of an archetype (Primary, Supporting, Shadow) that provide deeper insight into personal dynamics.
- **Quizzes**: Interactive sets of questions and answers to help users identify their dominant archetypes.
- **gRPC API**: A powerful API to query archetype data, submit quiz responses, and retrieve personalized insights.

## gRPC API Methods

The Archetype Microservice exposes the following gRPC methods for interaction:

- **GetArchetypes**: Retrieves a list of all archetypes with basic information.
  - **Input**: `GetArchetypesInputPB` (empty input)
  - **Output**: `AllArchetypesPB` (list of short archetype profiles)
- **GetArchetype**: Fetches detailed information about a specific archetype by its ID.
  - **Input**: `GetArchetypeInputPB` (requires an ID)
  - **Output**: `ArchetypePB` (detailed archetype information)
- **GetActiveQuiz**: Retrieves the currently active quiz for users to take.
  - **Input**: `GetActiveQuizInputPB` (empty input)
  - **Output**: `QuizPB` (quiz details with questions)
- **CheckQuestion**: Submits answers for a specific question in a quiz and checks them.
  - **Input**: `CheckQuestionInputPB` (question number, answers, and quiz take ID)
  - **Output**: `TakeQuizPB` (updated quiz take information)
- **StartQuiz**: Initiates a new quiz session for a user.
  - **Input**: `StartQuizInputPB` (quiz ID and user ID)
  - **Output**: `TakeQuizPB` (quiz take information with start timestamp)
- **FinishQuiz**: Completes a quiz session and provides results.
  - **Input**: `FinishQuizInputPB` (quiz take ID)
  - **Output**: `TakeQuizPB` (final quiz take information with results)

## Usage

### Exploring Archetypes and Modes

Use the gRPC API to query information about archetypes and their associated modes. Each mode includes a description, symbolic task, and sometimes astrological context to guide personal reflection.

### Taking a Quiz

Interact with the quiz endpoints to retrieve questions and submit answers. The system will analyze responses to suggest potential archetypes that resonate with the user's identity patterns.

## Contributing

Contributions are welcome! If you'd like to contribute to the Archetype Microservice, please follow these steps:

1. Fork the repository.
2. Create a new branch for your feature or bug fix.
3. Make your changes and commit them with descriptive messages.
4. Push your changes to your fork.
5. Submit a pull request to the main repository.

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Contact

For questions or feedback, please reach out to the project maintainer at [m.m.davaeiha@gmail.com] or open an issue on GitHub.

Thank you for exploring the Archetype Microservice! Dive into the world of self-discovery and symbolic understanding.
