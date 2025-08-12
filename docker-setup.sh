#!/bin/bash

# InstaCric Docker Setup Script

echo "🐳 InstaCric Docker Setup"
echo "========================"

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed. Please install Docker first."
    echo "   Visit: https://docs.docker.com/get-docker/"
    exit 1
fi

# Check if Docker Compose is installed
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose is not installed. Please install Docker Compose first."
    echo "   Visit: https://docs.docker.com/compose/install/"
    exit 1
fi

echo "✅ Docker and Docker Compose are available"
echo ""

# Build and start services
echo "🏗️  Building and starting InstaCric services..."
echo ""

# Build the backend service
echo "📦 Building backend Docker image..."
docker-compose build instacric-backend

if [ $? -eq 0 ]; then
    echo "✅ Backend image built successfully!"
else
    echo "❌ Failed to build backend image"
    exit 1
fi

echo ""

# Start the backend service
echo "🚀 Starting InstaCric backend..."
docker-compose up -d instacric-backend

if [ $? -eq 0 ]; then
    echo "✅ Backend service started successfully!"
else
    echo "❌ Failed to start backend service"
    exit 1
fi

echo ""
echo "⏳ Waiting for backend to be ready..."

# Wait for backend to be healthy
for i in {1..30}; do
    if curl -s http://localhost:8080/actuator/health > /dev/null 2>&1; then
        echo "✅ Backend is ready!"
        break
    fi
    
    if [ $i -eq 30 ]; then
        echo "❌ Backend failed to start within 30 seconds"
        echo "📋 Checking logs..."
        docker-compose logs instacric-backend
        exit 1
    fi
    
    echo "   Attempt $i/30 - waiting..."
    sleep 2
done

echo ""
echo "🎉 InstaCric Backend is running!"
echo ""
echo "🔗 Available endpoints:"
echo "   • Health Check: http://localhost:8080/actuator/health"
echo "   • Live Matches: http://localhost:8080/api/matches/live"
echo "   • Recent Matches: http://localhost:8080/api/matches/recent"
echo "   • Upcoming Matches: http://localhost:8080/api/matches/upcoming"
echo ""
echo "📱 To test with Flutter app:"
echo "   cd flutter_app"
echo "   flutter run"
echo ""
echo "🛑 To stop the backend:"
echo "   docker-compose down"
echo ""
echo "📊 To view logs:"
echo "   docker-compose logs -f instacric-backend"
