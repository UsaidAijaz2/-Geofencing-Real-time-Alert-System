# Geofencing Real-Time Alert System (Backend)

This is a highly scalable, event-driven backend built to support real-time geospatial processing for vehicle tracking. It ingests high-frequency GPS coordinate updates, parses them against complex multi-point polygon datasets (geofences), logs violations, and broadcasts entry/exit alerts to subscribing clients globally under millisecond latency.

## 🏗 System Architecture

The architecture utilizes a distributed streaming logic model to separate heavy geospatial parsing from the high-throughput ingestion API layer.

1. **Ingestion API Level (Go/Gin):**
   - High performance REST server handling validation and data standardization.
   - Synchronously writes `POST /vehicles/location` events to an Apache Kafka partition keyed by `vehicle_id` ensuring sequential order.
2. **Message Broker (Apache Kafka):** 
   - Acts as an event-buffer and decoupling pipeline. It allows the processing layer to scale horizontally independent of the API ingestion throughput.
3. **Processing Worker Daemon (Go):** 
   - A background consumer continuously pulling from Kafka. 
   - Executes PostGIS queries (`ST_Within`) against the geographical boundaries.
   - Consults Redis to determine previous vehicle states via set mathematics, resulting in concrete `entry` or `exit` event declarations.
4. **Relational Data & Geospatial Engine (PostgreSQL 15 + PostGIS):**
   - Primary data store for vehicle profiles, complex geofence representations (`GEOMETRY(Polygon)`), and violation history.
5. **Real-time Alert Pipeline (Redis Pub/Sub + WebSockets):** 
   - When a violation matches a trigger profile initialized in `alerts_config`, the worker commits a JSON alert securely to a Redis Channel.
   - The API Server dynamically pushes to active WebSocket client hubs listening at `ws://localhost:8080/ws/alerts`.

---

## 🚀 How to Run the Project Local Environment

The core infrastructure uses Docker for consistency across development and evaluation environments.

### 1. Requirements
Ensure you have the following installed locally:
- [Docker & Docker Compose](https://docs.docker.com/get-docker/)
- [Go 1.22+](https://go.dev/doc/install)
- Standard network tools: `curl` and `wscat` (install wscat via `npm i -g wscat`).

### 2. Standup the Entire Infrastructure
We have fully containerized the application. Boot PostgreSQL (with PostGIS installed), Redis, ZooKeeper, Apache Kafka, the API Server, and the Processing Worker all at once under the same network:
```bash
# From the project root where `docker-compose.yml` resides
docker-compose up -d --build
```
> Note: The Go services have `depends_on` rules applied so they will wait for Kafka to start and Postgres to become healthy before executing their entrypoints. In case of Kafka taking too long on initial boot, Docker will automatically restart the services.

### 3. Verify System Health
Check that all 5 containers are running stably:
```bash
docker-compose ps
```
The API Server maps internally to your host at `localhost:8080`.

---

## 🧪 Base Execution Flow Example

With your services up and running, you can trace the data flow using multiple endpoints. Below is a quick test to trigger a WebSocket alert.

### Step 1: Subscribe to Alerts via WebSocket
In a new terminal window, connect to the WebSocket endpoint:
```bash
wscat -c ws://localhost:8080/ws/alerts
```
*(Leave this terminal open. Data will magically appear here dynamically later.)*

### Step 2: Provision Core Data Models
Create a geographical polygon (A simple square enclosing Downtown)
```bash
curl -X POST http://localhost:8080/geofences -H "Content-Type: application/json" -d '{
  "name": "Downtown Square",
  "category": "restricted_zone",
  "coordinates": [
    [37.7749, -122.4194],
    [37.7849, -122.4194],
    [37.7849, -122.4094],
    [37.7749, -122.4094],
    [37.7749, -122.4194]
  ]
}'
```
*(Copy the generated `geo_...` ID from the response)*

Register a new Vehicle:
```bash
curl -X POST http://localhost:8080/vehicles -H "Content-Type: application/json" -d '{
  "vehicle_number": "TRK-001",
  "driver_name": "Tony Stark",
  "vehicle_type": "truck",
  "phone": "555-0100"
}'
```
*(Copy the generated `veh_...` ID from the response)*

### Step 3: Configure The Alert Rule
We only want alerting if Tony's truck `Enters` the Downtown Square:
```bash
curl -X POST http://localhost:8080/alerts/configure -H "Content-Type: application/json" -d '{
  "geofence_id": "<INSERT_GEO_ID>",
  "vehicle_id": "<INSERT_VEHICLE_ID>",
  "event_type": "entry"
}'
```

### Step 4: Trigger the Violation
Fire a location update that falls inside the bounds established in Step 2:
```bash
curl -X POST http://localhost:8080/vehicles/location -H "Content-Type: application/json" -d '{
  "vehicle_id": "<INSERT_VEHICLE_ID>",
  "latitude": 37.7800,
  "longitude": -122.4100,
  "timestamp": "2025-01-15T10:35:00Z"
}'
```

**Result:**
Look at your `Terminal 2 (Worker Logging)`: The worker will output that the boundary violation and state mismatch was detected inside PostgreSQL PostGIS geometry analysis.

Look at your `Terminal 3 (wscat)`: The API Service has pushed a completely nested JSON dataset out dynamically over the socket! This is ready for real-time Frontend visualization mapping!
