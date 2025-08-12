# InstaCric

A real-time cricket application featuring a Go backend with WebSocket communication and a Flutter mobile app.

## 🏏 Features

- **Real-time Data** - Live cricket scores and updates via WebSocket
- **Cross-platform** - Flutter app for Android, iOS, and Web
- **Cloud Storage** - Google Cloud Storage integration for static data
- **Containerized** - Docker support for easy deployment
- **High Performance** - Go backend with in-memory caching

## 🏗️ Architecture

```
┌─────────────────┐    WebSocket    ┌─────────────────┐
│  Flutter App    │◄──────────────►│   Go Backend    │
│  (Mobile/Web)   │                 │  (WebSocket)    │
└─────────────────┘                 └─────────────────┘
                                           │
                                           │ GCS Integration
                                           ▼
                                    ┌─────────────────┐
                                    │ Google Cloud    │
                                    │    Storage      │
                                    └─────────────────┘
```

## 📁 Project Structure

```
instacric/
├── backend/              # Go WebSocket backend
│   ├── cmd/             # Application entry point
│   ├── internal/        # Core business logic
│   ├── test/            # Testing utilities
│   └── Dockerfile       # Container configuration
├── flutter_app/         # Flutter mobile/web app
│   ├── lib/            # Dart application code
│   ├── android/        # Android-specific files
│   ├── web/           # Web-specific files
│   └── test/          # Flutter tests
└── docker-compose.yml   # Multi-service orchestration
```

## 🚀 Quick Start

### Prerequisites
- **Backend**: Go 1.21+, Google Cloud Storage account
- **Frontend**: Flutter SDK 3.10.0+, Dart 3.0.0+
- **Deployment**: Docker & Docker Compose

### Running with Docker (Recommended)

```bash
# Clone the repository
git clone <repository-url>
cd instacric

# Start all services
docker-compose up -d

# Backend will be available at: http://localhost:8080
# Frontend can be built and served separately
```

### Local Development

#### Backend
```bash
cd backend
go mod tidy
go run cmd/main.go
```

#### Flutter App
```bash
cd flutter_app
flutter pub get
flutter run
```

## 🔧 Configuration

### Backend Environment Variables
```bash
GOOGLE_APPLICATION_CREDENTIALS=path/to/service-account.json
GCS_BUCKET_NAME=your-bucket-name
PORT=8080
```

### Frontend Configuration
Update WebSocket URL in `flutter_app/lib/services/cricket_service.dart`

## 📡 API

### WebSocket Endpoint
- `ws://localhost:8080/ws` - Real-time cricket data stream

### Health Check
- `GET /health` - Backend health status

## 🐳 Docker Support

The project includes comprehensive Docker support:

- **Multi-stage builds** for optimized container size
- **Non-root user execution** for security
- **Health checks** for monitoring
- **Resource limits** for production deployment

## 🧪 Testing

### Backend
```bash
cd backend/test
python -m pytest
```

### Frontend
```bash
cd flutter_app
flutter test
```

## 📱 Supported Platforms

- **Android** ✅
- **iOS** ✅ 
- **Web** ✅
- **Desktop** ❌ (not configured)

## 🛠️ Technology Stack

### Backend
- **Go 1.21** - High-performance backend
- **WebSocket** - Real-time communication
- **Google Cloud Storage** - Static data persistence
- **Docker** - Containerization

### Frontend
- **Flutter 3.10+** - Cross-platform UI framework
- **Dart 3.0+** - Programming language
- **Provider** - State management
- **WebSocket** - Real-time data connection

## 📄 License

This project is licensed under the MIT License.

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## 📞 Support

For issues and questions, please create an issue in the GitHub repository.
