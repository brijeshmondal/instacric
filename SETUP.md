# InstaCric Development Setup Guide

## Prerequisites Installation

### 1. Install Java Development Kit (JDK 17)

**macOS (using Homebrew):**
```bash
# Install Homebrew if not already installed
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# Install OpenJDK 17
brew install openjdk@17

# Add to PATH (add to ~/.zshrc)
echo 'export PATH="/opt/homebrew/opt/openjdk@17/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

**Manual Installation:**
- Download from [Oracle JDK](https://www.oracle.com/java/technologies/downloads/) or [OpenJDK](https://openjdk.org/)

### 2. Install Apache Maven

**macOS (using Homebrew):**
```bash
brew install maven
```

**Manual Installation:**
- Download from [Apache Maven](https://maven.apache.org/download.cgi)
- Extract and add to PATH

### 3. Install Flutter SDK

**macOS:**
```bash
# Using Homebrew
brew install --cask flutter

# Or download from https://docs.flutter.dev/get-started/install/macos
```

**Manual Installation:**
- Download Flutter SDK from [Flutter.dev](https://docs.flutter.dev/get-started/install)
- Extract and add to PATH

### 4. Install Android Studio
- Download from [Android Studio](https://developer.android.com/studio)
- Install Android SDK and create an AVD (Android Virtual Device)

### 5. Install Xcode (macOS only - for iOS development)
- Install from Mac App Store
- Install Xcode command line tools: `xcode-select --install`

## Verification Commands

```bash
# Check Java version
java -version

# Check Maven version
mvn -version

# Check Flutter installation
flutter doctor

# Check Flutter devices
flutter devices
```

## Project Setup

1. **Clone/Download the project**
2. **Start the backend server:**
   ```bash
   cd backend
   mvn clean install
   mvn spring-boot:run
   ```

3. **In a new terminal, start the Flutter app:**
   ```bash
   cd flutter_app
   flutter pub get
   flutter run
   ```

## Development Workflow

### Backend Development
- The backend runs on `http://localhost:8080`
- API endpoints are available at `/api/matches/*`
- Live reload is enabled during development
- Check logs for debugging information

### Flutter Development
- Hot reload is available during development (press 'r' in terminal)
- Hot restart with 'R'
- Debug mode provides detailed error information

## Troubleshooting

### Common Issues

1. **"command not found: flutter"**
   - Ensure Flutter SDK is in your PATH
   - Run `flutter doctor` to diagnose issues

2. **"command not found: mvn"**
   - Install Maven using Homebrew: `brew install maven`
   - Or download manually and add to PATH

3. **Java version issues**
   - Ensure you're using JDK 17 or higher
   - Check with `java -version`

4. **Android emulator not starting**
   - Open Android Studio
   - Go to AVD Manager and create/start an emulator
   - Or connect a physical Android device with USB debugging enabled

5. **iOS simulator issues (macOS only)**
   - Open Xcode and start a simulator
   - Or run: `open -a Simulator`

6. **CORS errors**
   - Ensure backend is running before starting Flutter app
   - Check that the backend URL in Flutter matches the running server

## API Testing

You can test the backend APIs using curl:

```bash
# Test live matches
curl http://localhost:8080/api/matches/live

# Test recent matches
curl http://localhost:8080/api/matches/recent

# Test upcoming matches
curl http://localhost:8080/api/matches/upcoming

# Test specific match
curl http://localhost:8080/api/matches/1

# Test health endpoint
curl http://localhost:8080/actuator/health
```

## VS Code Extensions (Recommended)

Install these extensions for better development experience:

1. **Flutter** - Dart language support and Flutter tools
2. **Extension Pack for Java** - Java development tools
3. **Spring Boot Extension Pack** - Spring Boot development tools
4. **REST Client** - Test API endpoints directly in VS Code

## Production Deployment

### Backend
```bash
cd backend
mvn clean package
java -jar target/instacric-backend-1.0.0.jar
```

### Flutter
```bash
cd flutter_app
# For Android
flutter build apk --release

# For iOS (macOS only)
flutter build ios --release
```
