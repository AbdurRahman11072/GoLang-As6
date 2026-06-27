# SpotSync – Smart Parking & EV Charging Reservation API

A centralized platform for busy airports and malls to manage parking zones, specifically handling the high-demand reservation of limited EV charging spots. Built with Go, Echo v5, GORM, and PostgreSQL.

## Features
- **User Authentication**: JWT-based login with role-based access control (`driver` vs `admin`).
- **Parking Zones Management**: Admins can create, update, and manage parking zones with capacities.
- **Dynamic Availability**: Available spots are computed dynamically by counting active reservations.
- **Concurrency-Safe Reservations**: Safely handles high-demand EV charging spot booking without overbooking using database transactions and row-level locking (`FOR UPDATE`).
- **Clean Architecture**: Strictly separated layers (DTO, Handler, Service, Repository, Models).

## Tech Stack
- **Language**: Go 1.22
- **Framework**: Echo v5
- **Database**: PostgreSQL
- **ORM**: GORM
- **Validation**: go-playground/validator/v10
- **Authentication**: JWT & bcrypt

## Architecture Overview
The project follows clean architecture principles with strict layer boundaries:
- **Models**: Defines database schema.
- **Repositories**: Manages database queries and transactions. Handlers never access this directly.
- **Services**: Encompasses business logic (e.g. computing availability, executing reservations).
- **Handlers**: Extracts request payloads, parses JSON into DTOs, and returns HTTP standard JSON wrapper responses.
- **DTO**: Structured request and response types keeping internal state abstract from external APIs.

## Local Setup

1. **Clone the repository**:
   ```bash
   git clone <repo_url>
   cd spotsync
   ```

2. **Configure Environment Variables**:
   Update the `.env` file in the project root with your PostgreSQL credentials:
   ```env
   DSN="postgresql://user:password@localhost/spotsync?sslmode=disable"
   PORT=8080
   JWT_SECRET=super_secret_key
   ```

3. **Install Dependencies**:
   ```bash
   go mod tidy
   ```

4. **Run the Application**:
   Using standard go run:
   ```bash
   go run ./cmd/main.go
   ```
   Or using Air for hot-reload:
   ```bash
   air
   ```

## API Endpoints

| Method | Endpoint | Description | Access Level |
|---|---|---|---|
| POST | `/api/v1/auth/register` | Register new user | Public |
| POST | `/api/v1/auth/login` | Login | Public |
| POST | `/api/v1/zones` | Create parking zone | Admin |
| GET | `/api/v1/zones` | List all parking zones | Public |
| GET | `/api/v1/zones/:id` | Get single parking zone | Public |
| PATCH | `/api/v1/zones/:id` | Update parking zone | Admin |
| DELETE | `/api/v1/zones/:id` | Delete parking zone | Admin |
| POST | `/api/v1/reservations` | Reserve parking spot | Driver/Admin |
| GET | `/api/v1/reservations/my-reservations` | Get my reservations | Driver/Admin |
| DELETE | `/api/v1/reservations/:id` | Cancel reservation | Driver/Admin |
| GET | `/api/v1/reservations` | Get all reservations | Admin |
