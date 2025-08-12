# InstaCric Flutter App

A cross-platform mobile application for real-time cricket scores and updates, built with Flutter.

## Features

- **Real-time Updates** - Live cricket scores via WebSocket connection
- **Match Details** - Comprehensive match information and statistics
- **Player Profiles** - Detailed player statistics and information
- **Team Information** - Team details, rankings, and squad information
- **Tournament Data** - Tournament schedules, results, and standings
- **Cross-platform** - Runs on Android, iOS, and Web

## Architecture

- **WebSocket Integration** - Real-time data streaming from backend
- **Provider State Management** - Efficient state management with Provider
- **Responsive Design** - Optimized for mobile and web platforms
- **Cached Images** - Performance optimized image loading

## Project Structure

```
flutter_app/
├── lib/
│   ├── main.dart              # App entry point
│   ├── models/                # Data models
│   ├── screens/               # UI screens
│   ├── services/              # Business logic & API calls
│   └── widgets/               # Reusable UI components
├── android/                   # Android-specific configurations
├── web/                       # Web-specific configurations
└── test/                      # Unit and widget tests
```

## Getting Started

### Prerequisites
- Flutter SDK 3.10.0+
- Dart SDK 3.0.0+
- Android Studio / VS Code
- Android SDK (for Android development)
- Xcode (for iOS development on macOS)

### Installation

1. Get Flutter dependencies:
```bash
flutter pub get
```

2. Run the app:
```bash
# For mobile development
flutter run

# For web development
flutter run -d chrome
```

### Building for Production

```bash
# Android APK
flutter build apk

# Android App Bundle
flutter build appbundle

# iOS (macOS only)
flutter build ios

# Web
flutter build web
```

## Configuration

### Backend Connection
Update the WebSocket connection URL in `lib/services/cricket_service.dart` to point to your backend server.

### Environment Setup
Dependencies are managed in `pubspec.yaml`. Run `flutter pub get` to install all required packages.

## Main Dependencies

- **flutter**: UI framework
- **provider**: State management
- **http**: HTTP client for API calls
- **cached_network_image**: Optimized image loading
- **flutter_svg**: SVG image support
- **intl**: Internationalization support

## Testing

```bash
# Run all tests
flutter test

# Run tests with coverage
flutter test --coverage
```

## Platform Support

- ✅ Android
- ✅ iOS
- ✅ Web
- ❌ Desktop (not configured)

## Dependencies

All dependencies are managed within this folder using Flutter's package management system.
