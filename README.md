# go-siem

**go-siem** is a modular, containerized Security Information and Event Management (SIEM) demo project designed for modern cloud-native environments. It leverages Kafka for event streaming, Postgres for persistent storage, and Grafana for visualization. The architecture follows best practices for scalability, maintainability, and production readiness.

**Key features:**
- Event ingestion and production via dedicated Go microservices.
- Kafka for reliable, scalable event streaming.
- Postgres for structured event storage and migrations.
- Grafana for real-time analytics and dashboards.
- Automated database migrations using a dedicated migrator container.
- Production-grade Docker Compose setup with healthchecks, persistent volumes, and environment-based configuration.

**Architecture Overview:**
```
+-----------+      +--------+      +----------+      +-----------+      +---------+
| Producer  +----->| Kafka  +----->| Ingestor +----->| Postgres  +----->| Grafana |
+-----------+      +--------+      +----------+      +-----------+      +---------+
     |               |                |                  |                 |
 Emits login   Message broker    Consumes events     Central event     Visualizes
   events        (raw-logs)      from Kafka,         storage          events
                                 stores in DB
```

**MVP Data Flow:**  
Producer → Kafka (`raw-logs`) → Ingestor → Postgres → Grafana

- **Producer:** Emits login events to Kafka.
- **Kafka:** Message broker (KRaft mode, no ZooKeeper).
- **Ingestor:** Consumes events from Kafka, stores in Postgres.
- **Postgres:** Central event storage.
- **Grafana:** Visualizes stored events.

## Running the stack with Docker Compose

To start all services (Kafka, Postgres, Grafana, migrator, producer, ingestor) using Docker Compose:

```bash
# From the deployments/ directory (recommended)
docker compose up -d --build

# Or, from the project root, specify the env file path
docker compose --env-file deployments/.env -f deployments/docker-compose.yml up -d --build
```

- This command builds and starts all containers in detached mode.
- Make sure your `.env` file is present in the `deployments/` directory.
- The migrator service will run database migrations once and exit.
- Grafana will be available at [http://localhost:3000](http://localhost:3000) if ports are exposed.
- All services communicate internally via the Docker network; no host ports are exposed except Grafana.

**Summary:**
- Run the command above from the `deployments/` directory for correct path resolution, or specify the env file if running elsewhere.
- For troubleshooting, use `docker compose logs <service>` or `docker compose ps`.
- To stop and remove containers, use `docker compose down`.

## Environment setup

Before running the stack, copy `.env.example` from the project root to `deployments/.env` and fill in your own values:

```bash
cp ../.env.example .env
# Edit .env to set your credentials
```

This ensures Docker Compose loads the correct environment variables for your services.
