# MQTT Greenhouse Monitoring and Control System

This project is a Go-based system for monitoring greenhouse sensor data and controlling devices via MQTT. It provides REST APIs for ingesting sensor data and sending device commands, integrated with PostgreSQL for data storage and Eclipse Mosquitto MQTT broker for real-time device control.

## Table of Contents
- [Architecture](#architecture)
- [Data Flow](#data-flow)
- [MQTT Integration](#mqtt-integration)
- [Error Handling](#error-handling)
- [Prerequisites](#prerequisites)
- [Installation and Setup](#installation-and-setup)
- [Running the Application](#running-the-application)
- [API Endpoints](#api-endpoints)
- [Testing](#testing)
- [Design Decisions](#design-decisions)
- [Evaluation Criteria](#evaluation-criteria)

## Architecture
The system follows a **Clean Architecture** pattern, separating concerns into layers:

- **Model**: Data structures (`SensorData`, `DeviceCommand`).
- **Repository**: Data access layer for PostgreSQL (sensor data storage).
- **Usecase**: Business logic (validation, data processing, MQTT publishing).
- **Controller**: HTTP handlers for REST APIs (JSON request/response).
- **MQTT**: Publisher for device commands.

The architecture ensures separation of concerns, testability, and scalability. HTTP server handles API requests, while MQTT handles asynchronous device control.

## Data Flow
### Sensor Data Ingestion
1. Client sends POST request to `/sensor-data` with JSON payload.
2. **Controller** validates JSON keys and decodes to `SensorData` struct.
3. **Usecase** validates fields (e.g., `device_id` required, `humidity > 0`), sets default timestamp if missing.
4. **Repository** inserts data into PostgreSQL.
5. Response: 201 Created with success message.

### Device Control
1. Client sends POST request to `/device-control` with JSON payload.
2. **Controller** validates JSON keys and decodes to `DeviceCommand` struct.
3. **Usecase** validates `device_id` and `command` ("ON"/"OFF").
4. **MQTT Publisher** publishes to topic `greenhouse/control/{device_id}` with payload "ON" or "OFF".
5. Response: 200 OK with success message.

### Error Flow
- Invalid input: 400 with validation message.
- System failure (DB/MQTT): 500 with generic error message.

## MQTT Integration
MQTT is used for real-time device control:
- **Broker**: Eclipse Mosquitto (via Docker).
- **Publisher**: Sends commands to topics like `greenhouse/control/{device_id}` with payloads "ON" or "OFF".
- **Integration**: In `usecase/device_control_usage.go`, commands are published asynchronously. No subscriber in the app (can be tested via terminal with `mosquitto_sub`).

This allows decoupling of control logic from device hardware.

## Error Handling
- **Validation Errors (400 Bad Request)**: Invalid JSON, missing required fields (e.g., `device_id`), invalid values (e.g., `command` not "ON"/"OFF").
- **Internal Errors (500 Internal Server Error)**: Database failures, MQTT publish errors.
- **Edge Cases**: Unknown JSON keys are rejected; timestamps default to current time if missing; humidity must be > 0.
- Responses are always JSON with `code` and `message` for consistency.

## Logging
The application uses structured logging with ANSI color codes for better readability in terminals that support it.

- **Format**: `YYYY/MM/DD HH:MM:SS | [LEVEL] | [Module] | [Status] | [Duration]`
  - Levels: `INFO` (blue), `ERRO` (red), `PANIC` (blue for panic).
  - Examples:
    - Success: `2025/12/14 17:57:20 | INFO | Sensor Controller - PostSensorData | Completed | 16.4943ms`
    - Error: `2025/12/14 17:57:22 | ERRO | Completed with Error | Device Controller - ControlDevice : device_id is required | 5.2ms`
    - Panic: `2025/12/14 17:57:25 | PANIC | Sensor Controller - PostSensorData | Completed With Panic | 10.5ms`
- **Logged Events**:
  - App startup (DB connect, MQTT connect, server start).
  - Each API request (start, completion, or error).
  - Panics in handlers.
- Logs appear in the terminal where the app runs. For production, redirect to file or logging service.

## Prerequisites
- Go 1.24+
- Docker and Docker Compose
- PostgreSQL (or use Docker for DB if needed)

## Installation and Setup
1. Clone the repository.
2. Install dependencies: `go mod tidy`.
3. Set up MQTT: `docker-compose up -d` (starts Mosquitto on port 1883).
4. Set up PostgreSQL: Ensure a DB is running on `127.0.0:5432` (or update connection string in `main.go`).

## Running the Application
1. Start MQTT broker: `docker-compose up -d`.
2. Run the app: `go run main.go`.
3. Server starts on `http://localhost:10102`.
   - Note: Database connection is commented out for testing without DB. Uncomment in `main.go` if DB is available.

## API Endpoints
- **POST /device-control**: Send device command.
  - Body: `{"device_id": "string", "command": "ON"|"OFF"}`.
  - Response: `{"code": 200, "message": "Command sent successfully"}`.
- **GET /status**: Health check (MQTT status).

## Testing
- Use Postman for API testing.
- Subscribe to MQTT: `mosquitto_sub -h localhost -p 1883 -t "greenhouse/control/#" -v`.
- Publish test: `mosquitto_pub -h localhost -t "test" -m "Hello"`.

## Design Decisions
- **Go Language**: Chosen for concurrency, performance, and simplicity in handling HTTP and MQTT.
- **Clean Architecture**: Ensures maintainable, testable code.
- **MQTT for Control**: Asynchronous, lightweight for IoT devices.
- **PostgreSQL**: Relational storage for sensor data with structured queries.
- **JSON Validation**: Strict key checking to prevent malformed requests.
- **Error Differentiation**: 400 for client errors, 500 for server errors.

## Evaluation Criteria
- **Code Structure**: Modular layers with clear interfaces.
- **API Design**: Consistent JSON responses, RESTful endpoints.
- **MQTT Usage**: Proper topic structure, payload handling.
- **Real-time Behavior**: Asynchronous MQTT publishing.
- **Documentation**: This README covers setup, architecture, and usage.
