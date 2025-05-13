# Archetype Project

Welcome to the Archetype Project! This project is designed to explore and define personal identity through a unique framework of archetypes and modes. Using GraphQL for API interactions and MongoDB for data storage, this application provides tools for users to engage with quizzes, explore different aspects of their personality, and understand their relational and symbolic patterns.

## Overview

The Archetype Project allows users to:

- Discover their personal archetypes through interactive quizzes.
- Explore detailed descriptions of different modes (Primary, Supporting, Shadow) associated with each archetype.
- Reflect on their identity and personal growth through symbolic tasks and astrological insights.

## Getting Started

### Prerequisites

- Go (Golang) - for running the server and generating GraphQL code.
- MongoDB - for storing archetype, mode, and quiz data.
- Node.js (optional) - if integrating with frontend applications.

### Installation

1. **Clone the Repository**

   ```bash
   git clone https://github.com/visakm/archetype-service.git
   cd archetype
   ```

2. **Set Up MongoDB**
   Ensure MongoDB is installed and running on your system. You can configure the connection settings in the project as needed.

3. **Install Dependencies**

   ```bash
   make tidy
   ```

4. **Generate GraphQL Code**
   This project uses `gqlgen` to generate GraphQL server code from schema definitions.

   ```bash
   make gqlgen
   ```

5. **Seed the Database**
   Run the seed scripts to populate MongoDB with initial archetype, mode, and quiz data.

   ```bash
   make seed
   ```

6. **Run the Server**
   Start the GraphQL server to handle API requests.

   ```bash
   make run
   ```

   The server will typically run on `localhost:3000` unless configured otherwise. You can access the GraphQL playground at `http://localhost:3000/` to interact with the API.

## Project Structure

- **graph/**: Contains GraphQL schema definitions, resolvers, and generated code.
  - **models/**: Defines the data structures used in the application.
  - **resolvers/**: Contains the logic for handling GraphQL queries and mutations.
  - **schema/**: GraphQL schema files defining types, queries, and mutations.
- **seeds/**: Scripts to populate the database with initial data for archetypes, modes, and quizzes.

## Key Features

- **Archetypes**: Core identity patterns such as Mirror, Map, Collectivephile, and more. Each archetype represents a unique way of understanding and interacting with the world.
- **Modes**: Different expressions of an archetype (Primary, Supporting, Shadow) that provide deeper insight into personal dynamics.
- **Quizzes**: Interactive sets of questions and answers to help users identify their dominant archetypes.
- **GraphQL API**: A powerful API to query archetype data, submit quiz responses, and retrieve personalized insights.
- **Models**: Data structures that define archetypes, quizzes, and other entities in the system. These models are used throughout the application to maintain consistency and type safety.
- **Queries**: GraphQL queries that allow clients to retrieve specific data:
  - `archetype(id: ID!)`: Fetch a specific archetype by its ID with complete details
  - `archetypes`: Retrieve a list of all archetypes with basic information
  - `quiz`: Get the currently active quiz for users to take
- **Mutations**: GraphQL mutations for modifying data:
  - `takeQuiz`: Submit quiz responses and receive personalized archetype results

## Usage

### Exploring Archetypes and Modes

Use the GraphQL API to query information about archetypes and their associated modes. Each mode includes a description, symbolic task, and sometimes astrological context to guide personal reflection.

### Taking a Quiz

Interact with the quiz endpoint to retrieve questions and submit answers. The system will analyze responses to suggest potential archetypes that resonate with the user's identity patterns.

## Contributing

Contributions are welcome! If you'd like to contribute to the Archetype Project, please follow these steps:

1. Fork the repository.
2. Create a new branch for your feature or bug fix.
3. Make your changes and commit them with descriptive messages.
4. Push your changes to your fork.
5. Submit a pull request to the main repository.

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Contact

For questions or feedback, please reach out to the project maintainer at [m.m.davaeiha@gmail.com] or open an issue on GitHub.

Thank you for exploring the Archetype Project! Dive into the world of self-discovery and symbolic understanding.
