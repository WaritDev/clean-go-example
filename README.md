# Recruiting Web Backend

## Tech Stack
- **Golang**: Backend development language for its performance, concurrency support, and simplicity.
- **Postgres**: SQL database for its flexibility and scalability.
- **GO-Fiber**: Web framework for Golang, offering routing, middleware support, fast performance, and ease of use.
- **Docker**: Containerization for easy deployment, scaling, and development

## Installation

1. Clone this repository:

    ```bash
    git clone https://github.com/cnc-csku/cnc-recruit-backend.git
    ```

2. Install dependencies:

    ```bash
    go mod tidy
    ```

3. Set up environment variables: Create a `.env` file based on `.env.example` and fill in the required configurations.

    ```bash
    cp .env.example .env
    ```

4. Run the application

   4.1 Docker Compose:
    ```bash
    docker-compose up -d --build
    ```

   4.2 Local Development (option):

    ```bash
    go run main.go
    ```

## Migration Usage

1. Start PostgreSQL Server:

    ```bash
    docker-compose up -d
    ```

2. Initialize the Schema and apply all migration files:

    ```bash
    make migrate-up
    ```

### Additional Commands
4. Revert Migrations by Step:
   ```bash
   make migrate-down step=<number>
   ```
   `number` (optional): default=1 
5. Create a New Migration File:
   ```bash
   make migrate-make name=<migration_name>
   ```
   `migration_name` is required 
