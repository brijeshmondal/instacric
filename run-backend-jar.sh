#!/bin/bash

# InstaCric Backend JAR Runner Script

echo "🏏 InstaCric Backend JAR Runner"
echo "==============================="

# Set up environment
source ~/dev-tools/setup-env.sh

# Navigate to backend directory
cd "$(dirname "$0")/backend"

echo "📦 Building the backend JAR file..."
mvn clean package -DskipTests

if [ $? -eq 0 ]; then
    echo "✅ Backend JAR built successfully!"
else
    echo "❌ Failed to build backend JAR"
    exit 1
fi

echo ""
echo "🚀 Starting InstaCric backend server..."
echo "   Server will start on: http://localhost:8080"
echo "   Press Ctrl+C to stop the server"
echo ""

# Run the JAR file
java -jar target/instacric-backend-1.0.0.jar
