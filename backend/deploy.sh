#!/bin/bash

# InstaCric Backend Deployment Script
echo "Building and deploying InstaCric Cricket Backend..."

# Stop any existing containers
echo "Stopping existing containers..."
docker-compose down

# Build the new image
echo "Building Docker image..."
docker-compose build

# Start the services
echo "Starting services..."
docker-compose up -d

# Show status
echo "Checking service status..."
docker-compose ps

echo ""
echo "✅ InstaCric Backend deployed successfully!"
echo ""
echo "API Endpoints available at:"
echo "  Health Check: http://localhost:8080/health"
echo "  Live Matches: http://localhost:8080/api/v1/matches/live"
echo "  All Matches:  http://localhost:8080/api/v1/matches"
echo "  WebSocket:    ws://localhost:8080/ws"
echo ""
echo "To view logs: docker-compose logs -f"
echo "To stop: docker-compose down"
