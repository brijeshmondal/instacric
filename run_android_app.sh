#!/bin/bash
export PATH="/Users/Brijesh/dev-tools/flutter/bin:$PATH"
export ANDROID_HOME="/Users/Brijesh/Library/Android/sdk"
export ANDROID_SDK_ROOT="/Users/Brijesh/Library/Android/sdk"
cd /Users/Brijesh/Documents/Github/instacric/flutter_app
echo "Current directory: $(pwd)"
echo "Pubspec exists: $(ls -la pubspec.yaml)"
echo "Android SDK: $ANDROID_HOME"
echo "Running Flutter app..."
flutter run -d emulator-5554
