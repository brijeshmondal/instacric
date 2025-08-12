# InstaCric Mobile App Setup Guide

## Current Status ✅

1. **Web App**: ✅ Running at `http://localhost:3000` (Flutter web app)
2. **Backend API**: ✅ Running successfully at `http://localhost:8080`
3. **Android Studio**: ✅ Setup completed
4. **Android Emulator**: ✅ Running (emulator-5554)
5. **Android App**: 🔧 Updated to modern Flutter Gradle plugin - rebuilding!atus ✅

1. **Web App**: ✅ Running at `http://localhost:3000` (Flutter web app)
2. **Backend API**: ✅ Running successfully at `http://localhost:8080`
3. **Android Studio**: ✅ Setup completed
4. **Android Emulator**: ✅ Running (emulator-5554)
5. **Android App**: 🔧 Fixed Kotlin conflicts - Final build in progress!ic Mobile App Setup Guide

## Current Status ✅

1. **Web App**: ✅ Running at `http://localhost:3000` (Flutter web app)
2. **Backend API**: ✅ Running successfully at `http://localhost:8080`
3. **Android Studio**: ✅ Setup completed
4. **Android Emulator**: ✅ Running (emulator-5554)
5. **Android App**: � Fixed assets - InstaCric launching on Android!

## Available Endpoints 🚀

- Live Matches: `http://localhost:8080/api/matches/live`
- Recent Matches: `http://localhost:8080/api/matches/recent`
- Upcoming Matches: `http://localhost:8080/api/matches/upcoming`

## Mobile Emulator Setup 📱

## Quick Android Setup 🚀

### Option 1: Using Android Studio (Recommended)
1. **Android Studio is opening** - Complete the setup wizard
2. **Install Android SDK** - Let Android Studio download components
3. **Create Virtual Device** - Use AVD Manager in Android Studio
4. **Run the app:**
   ```bash
   cd flutter_app
   flutter run
   ```

### Option 2: Manual Setup (In Progress)
The manual Android SDK setup is installing in the background. You can check progress with:
```bash
source ~/dev-tools/setup-env.sh
flutter doctor
```

### Android Setup
The Android SDK is currently being installed. Once complete, you can:

1. **Check available emulators:**
   ```bash
   flutter emulators
   ```

2. **Start Android emulator:**
   ```bash
   ./start-android-emulator.sh
   ```

3. **Or manually:**
   ```bash
   emulator -avd InstaCric_Pixel &
   cd flutter_app
   flutter run -d emulator-5554
   ```

### iOS Setup
For iOS development, you need Xcode installed:

1. **Install Xcode from App Store** (this is currently in progress via brew)
2. **Check available simulators:**
   ```bash
   xcrun simctl list devices available
   ```

3. **Start iOS simulator:**
   ```bash
   ./start-ios-simulator.sh
   ```

4. **Or manually:**
   ```bash
   open -a Simulator
   cd flutter_app
   flutter run -d ios
   ```

## Quick Commands 🛠️

```bash
# Check Flutter setup
flutter doctor

# Check available devices
flutter devices

# Run on web
cd flutter_app && flutter run -d chrome

# Run on Android (once emulator is ready)
cd flutter_app && flutter run -d android

# Run on iOS (once simulator is ready)
cd flutter_app && flutter run -d ios
```

## Troubleshooting 🔧

1. **If Android emulator doesn't work:**
   ```bash
   source ~/dev-tools/setup-env.sh
   flutter doctor --android-licenses
   ```

2. **If iOS simulator doesn't work:**
   - Ensure Xcode is fully installed
   - Open Xcode and accept license agreements
   - Install iOS simulators via Xcode

3. **Backend not connecting:**
   - Ensure Docker container is running: `docker-compose ps`
   - Test API: `curl http://localhost:8080/api/matches/live`

## Next Steps 📋

1. Wait for Android SDK installation to complete
2. Wait for Xcode installation to complete
3. Run the emulator startup scripts
4. Test the InstaCric app on both platforms

The app should automatically connect to your running backend and display live cricket matches! 🏏
