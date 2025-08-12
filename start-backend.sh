#!/bin/bash

# InstaCric Backend Startup Script

echo "🏏 Starting InstaCric Backend Server..."

# Check if Java is installed
if ! command -v java &> /dev/null; then
    echo "❌ Java is not installed. Please install JDK 17 or higher."
    exit 1
fi

# Check if Maven is installed
if ! command -v mvn &> /dev/null; then
    echo "❌ Maven is not installed. Please install Maven 3.6 or higher."
    exit 1
fi

# Navigate to backend directory
cd "$(dirname "$0")/backend"

echo "📦 Building the application..."
mvn clean install -q

if [ $? -eq 0 ]; then
    echo "✅ Build successful!"
    echo "🚀 Starting server on http://localhost:8080"
    mvn spring-boot:run
else
    echo "❌ Build failed. Please check the error messages above."
    exit 1
fi
