#!/bin/bash

# InstaCric Android Emulator Startup Script
echo "🚀 Starting InstaCric Android Emulator..."

# Source development environment
source ~/dev-tools/setup-env.sh

# Check if emulator exists
echo "📱 Checking available emulators..."
emulator -list-avds

# Start the InstaCric Pixel emulator
echo "🔄 Starting InstaCric_Pixel emulator..."
emulator -avd InstaCric_Pixel -netdelay none -netspeed full &

# Wait for emulator to boot
echo "⏳ Waiting for emulator to boot..."
sleep 10

# Start Flutter app on Android
echo "📱 Launching InstaCric app on Android..."
cd flutter_app
flutter run -d emulator-5554

echo "✅ InstaCric Android app launched!"
