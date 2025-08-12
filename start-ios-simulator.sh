#!/bin/bash

# InstaCric iOS Simulator Startup Script
echo "🚀 Starting InstaCric iOS Simulator..."

# Check if Xcode and simulators are available
echo "📱 Checking available iOS simulators..."
xcrun simctl list devices available

# Boot iPhone 15 Pro simulator (or latest available)
echo "🔄 Starting iPhone 15 Pro simulator..."
xcrun simctl boot "iPhone 15 Pro" 2>/dev/null || echo "Note: iPhone 15 Pro not found, trying other simulators..."

# Open Simulator app
open -a Simulator

# Wait for simulator to boot
echo "⏳ Waiting for simulator to boot..."
sleep 15

# Start Flutter app on iOS
echo "📱 Launching InstaCric app on iOS..."
cd flutter_app
flutter run -d ios

echo "✅ InstaCric iOS app launched!"
