# Payment & Shopping Microservices

This project is a backend system built using Go and Echo, consisting of two microservices: **Payment Service** and **Shopping Service**. It supports managing e-commerce transactions with both REST and gRPC APIs, designed to ensure consistency and scalability.

## Features

- Microservices architecture: Payment & Shopping services
- RESTful APIs with Swagger documentation
- gRPC support for Payment Service
- JWT-based authentication
- MongoDB as database
- Job scheduling for automated tasks (e.g., data cleanup)
- Unit testing for core functionality
- Docker containerization
- Deployment on Google Cloud Run

## Tech Stack

- Go
- Echo
- MongoDB
- gRPC
- Docker
- Google Cloud Run
- Swagger
- Cloud Scheduler

## Getting Started

1. **Clone the repository**
   ```bash
   git clone https://github.com/yourusername/payment-shopping-microservices.git
   cd payment-shopping-microservices
Run with Docker

bash
Copy
Edit
docker-compose up --build
View API Documentation

REST: http://localhost:<port>/swagger/index.html

gRPC: See proto definitions in the /proto folder

Run Unit Tests

bash
Copy
Edit
go test ./...
Deployment
The services are deployed publicly using Google Cloud Run, with images built from Docker containers. Background jobs are managed with Cloud Scheduler.

Built as part of the Hacktiv8 Golang Immersive Program – 2025.
