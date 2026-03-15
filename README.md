# Geofencing Real-Time Alert System

A high-performance, scalable system for real-time vehicle tracking and geofence monitoring.

## 🚀 Overview
This system allows users to define geofences (safe or restricted zones) and track vehicles in real-time. When a vehicle enters or exits a restricted zone, the system instantly processes the violation and broadcasts alerts via WebSockets.

## 🛠 Tech Stack
| Component | Technology |
| :--- | :--- |
| **Frontend** | React, Vite, Leaflet, Lucide Icons |
| **API Server** | Go (Golang), Gin Framework |
| **Worker Service** | Go (Golang) |
| **Database** | PostgreSQL + PostGIS (Spatial data) |
| **Messaging** | Kafka (Location stream) |
| **Caching/PubSub** | Redis |
| **Orchestration** | Docker Compose |

## 🏗 Architecture
1. **Frontend**: Interactive map dashboard for drawing geofences and viewing real-time vehicle movement.
2. **API**: RESTful endpoints for CRUD operations and a WebSocket endpoint for real-time alerts.
3. **Kafka**: Acts as a high-throughput buffer for incoming vehicle location pings.
4. **Worker Service**: Consumes location pings, performs spatial checks (`ST_Within`) against geofences, and logs violations.
5. **Redis**: Handles real-time alert broadcasting and stores temporary state (e.g., "last known zone" for entry/exit logic).

## 🚦 Getting Started

### 1. Backend & Infrastructure (Docker)
The backend services (API, Worker, Kafka, Postgres, Redis) are orchestrated via Docker Compose:
```bash
# Start all backend services
docker-compose up --build
```
- **API Server**: http://localhost:8080
- **Database Port**: 5432
- **Redis Port**: 6379

### 2. Frontend Development (Local)
The frontend is managed separately for faster development iterations:
```bash
cd frontend
npm install
npm run dev
```
- **Frontend Dashboard**: http://localhost:5173

## 🌐 Deployment
The project supports various deployment strategies, including a **Hybrid Setup** (highly recommended for performance):
- **Frontend**: Hosted on [Netlify](https://animated-crumble-a74b4c.netlify.app/) (Global CDN).
- **Backend**: Hosted locally accessed using ngrok

## 🐳 Docker Hub Images
Full step-by-step instructions for building and pushing your own images can be found in the **[Deployment Guide](file:///Users/usaid/.gemini/antigravity/brain/2bf1d96b-536f-4c1d-bce8-9b832359d9ce/deployment_guide.md#docker-hub-publishing-guide)**.

- **API Server**: `docker pull [YOUR_DOCKER_USERNAME]/geofence-api`
- **Worker Service**: `docker pull [YOUR_DOCKER_USERNAME]/geofence-worker`

To run using Docker Hub images, update your `docker-compose.yml` to use `image:` tags instead of `build:`.

## 📁 Project Structure
- `/frontend`: React application (Map Dashboard).
- `/backend`: Core logic.
    - `/cmd/api`: REST API & WebSocket server.
    - `/cmd/worker`: Spatial processing engine.
    - `/internal`: Shared packages (DB, Kafka, Redis).
- `docker-compose.yml`: Local environment orchestration.


ngrok http --domain=digestedly-halterlike-charlene.ngrok-free.dev 8080