#!/bin/bash

# InstaCric Backend Docker Deployment Script
# This script builds and deploys the InstaCric backend using Docker

set -e

echo "🚀 InstaCric Backend Docker Deployment"
echo "======================================"

# Check if required files exist
if [ ! -f "gcs-service-account.json" ]; then
    echo "❌ Error: gcs-service-account.json not found!"
    echo "   Please ensure you have the Google Cloud Service Account credentials file."
    exit 1
fi

if [ ! -f ".env.docker" ]; then
    echo "⚠️  Warning: .env.docker not found. Using default environment variables."
    echo "   Consider copying .env.docker.example to .env.docker and updating values."
fi

# Build the Docker image
echo "🔨 Building Docker image..."
docker build -t instacric-backend:latest .

if [ $? -eq 0 ]; then
    echo "✅ Docker image built successfully!"
else
    echo "❌ Docker build failed!"
    exit 1
fi

# Check if we should run the container
read -p "🤔 Do you want to start the container now? (y/n): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "🚀 Starting InstaCric backend container..."
    
    # Stop existing container if running
    docker-compose down 2>/dev/null || true
    
    # Start the new container
    if [ -f ".env.docker" ]; then
        docker-compose --env-file .env.docker up -d
    else
        docker-compose up -d
    fi
    
    echo "⏳ Waiting for container to be healthy..."
    sleep 10
    
    # Check container status
    if docker-compose ps | grep -q "Up"; then
        echo "✅ InstaCric backend is running!"
        echo "🌐 Access the API at: http://localhost:8080"
        echo "📊 Health check: http://localhost:8080/health"
        echo ""
        echo "📋 To view logs: docker-compose logs -f"
        echo "🛑 To stop: docker-compose down"
    else
        echo "❌ Container failed to start. Check logs with: docker-compose logs"
        exit 1
    fi
else
    echo "✅ Docker image ready! Run 'docker-compose up -d' when ready."
fi

echo ""
echo "🎯 Deployment complete!"
