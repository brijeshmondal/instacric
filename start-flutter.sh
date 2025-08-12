#!/bin/bash

# InstaCric Flutter App Startup Script

echo "📱 Starting InstaCric Flutter App..."

# Check if Flutter is installed
if ! command -v flutter &> /dev/null; then
    echo "❌ Flutter is not installed. Please install Flutter SDK."
    echo "   Visit: https://docs.flutter.dev/get-started/install"
    exit 1
fi

# Navigate to flutter_app directory
cd "$(dirname "$0")/flutter_app"

echo "📦 Getting Flutter dependencies..."
flutter pub get

if [ $? -eq 0 ]; then
    echo "✅ Dependencies installed successfully!"
    echo "🚀 Starting Flutter app..."
    echo "   Make sure you have an emulator running or device connected."
    flutter run
else
    echo "❌ Failed to get dependencies. Please check the error messages above."
    exit 1
fi
