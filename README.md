# InstaCric - Cricket Scoring App

A comprehensive cricket scoring application similar to Cricbuzz, built with Flutter for mobile and Java Spring WebFlux for the backend.

## Project Structure

```
instacric/
├── flutter_app/          # Flutter mobile application
│   ├── lib/
│   │   ├── main.dart
│   │   ├── models/        # Data models
│   │   ├── screens/       # UI screens
│   │   ├── services/      # API services
│   │   └── widgets/       # Custom widgets
│   ├── android/           # Android configuration
│   └── pubspec.yaml
├── backend/               # Java Spring WebFlux backend
│   ├── src/main/java/com/instacric/backend/
│   │   ├── controller/    # REST controllers
│   │   ├── service/       # Business logic
│   │   ├── model/         # Data models
│   │   └── config/        # Configuration
│   └── pom.xml
└── README.md
```

## Features

### Flutter App Features
- **Live Cricket Scores**: Real-time cricket match scores and updates
- **Match Details**: Comprehensive match information including scorecards
- **Multiple Match Types**: Support for Test, ODI, T20I matches
- **Beautiful UI**: Modern Material Design interface
- **Cross-platform**: Runs on both Android and iOS
- **Real-time Updates**: Live score updates from the backend

### Backend Features
- **Spring WebFlux**: Reactive programming with Netty server
- **RESTful APIs**: Well-structured REST endpoints
- **Mock Data**: Comprehensive mock cricket data
- **Live Streaming**: Server-sent events for real-time updates
- **CORS Support**: Cross-origin resource sharing enabled
- **Health Monitoring**: Spring Boot Actuator integration

## Quick Start

### Prerequisites
- **Flutter**: Install Flutter SDK (3.10.0 or higher)
- **Java**: JDK 17 or higher
- **Maven**: 3.6 or higher
- **Android Studio** (for Android development)
- **Xcode** (for iOS development - macOS only)

### Backend Setup

1. Navigate to the backend directory:
   ```bash
   cd backend
   ```

2. Build and run the Spring Boot application:
   ```bash
   mvn clean install
   mvn spring-boot:run
   ```

3. The backend will start on `http://localhost:8080`

4. Test the API:
   ```bash
   curl http://localhost:8080/api/matches/live
   ```

### Flutter App Setup

1. Navigate to the Flutter app directory:
   ```bash
   cd flutter_app
   ```

2. Install dependencies:
   ```bash
   flutter pub get
   ```

3. Run the app:
   ```bash
   # For Android
   flutter run

   # For iOS (macOS only)
   flutter run -d ios
   ```

## API Endpoints

### Matches
- `GET /api/matches/live` - Get live matches
- `GET /api/matches/recent` - Get recent completed matches
- `GET /api/matches/upcoming` - Get upcoming matches
- `GET /api/matches/{id}` - Get specific match details
- `GET /api/matches/live/stream` - Server-sent events for live updates

### Health Check
- `GET /actuator/health` - Application health status

## Development

### Backend Development
The backend uses Spring WebFlux with Netty for high-performance reactive programming:

- **Models**: Located in `com.instacric.backend.model`
- **Services**: Business logic in `com.instacric.backend.service`
- **Controllers**: REST endpoints in `com.instacric.backend.controller`
- **Configuration**: App config in `com.instacric.backend.config`

### Flutter Development
The Flutter app follows clean architecture principles:

- **Models**: Data classes in `lib/models/`
- **Services**: API integration in `lib/services/`
- **Screens**: UI screens in `lib/screens/`
- **Widgets**: Reusable components in `lib/widgets/`

### Mock Data
The backend currently serves mock cricket data. In a production environment, you would integrate with real cricket APIs like:
- Cricbuzz API
- ESPNCricinfo API
- SportRadar API

## Building for Production

### Backend
```bash
mvn clean package
java -jar target/instacric-backend-1.0.0.jar
```

### Flutter
```bash
# Android APK
flutter build apk --release

# iOS (macOS only)
flutter build ios --release
```

## Technologies Used

### Frontend (Flutter)
- **Flutter**: Cross-platform mobile framework
- **Provider**: State management
- **HTTP**: API communication
- **Material Design**: UI components

### Backend (Java)
- **Spring Boot**: Application framework
- **Spring WebFlux**: Reactive web framework
- **Netty**: High-performance server
- **Lombok**: Boilerplate code reduction
- **Jackson**: JSON processing

## Future Enhancements

1. **Real API Integration**: Connect to live cricket APIs
2. **User Authentication**: User accounts and preferences
3. **Push Notifications**: Live score notifications
4. **Offline Support**: Cached data for offline viewing
5. **Social Features**: Share scores and commentary
6. **Statistics**: Player and team statistics
7. **Multiple Languages**: Internationalization support

## Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For support and questions, please open an issue in the GitHub repository.
