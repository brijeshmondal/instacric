<!-- Use this file to provide workspace-specific custom instructions to Copilot. For more details, visit https://code.visualstudio.com/docs/copilot/copilot-customization#_use-a-githubcopilotinstructionsmd-file -->

# InstaCric Project Instructions

This is a cricket scoring application with two main components:
1. **Flutter Mobile App** - Cross-platform mobile application for Android and iOS
2. **Java Spring WebFlux Backend** - Reactive backend service with Netty server

## Project Structure Guidelines

### Flutter App (`flutter_app/`)
- Follow Flutter/Dart naming conventions (snake_case for files, camelCase for variables)
- Use Provider for state management
- Implement responsive design for different screen sizes
- Follow Material Design guidelines
- Keep widgets modular and reusable

### Java Backend (`backend/`)
- Follow Java naming conventions (camelCase for variables, PascalCase for classes)
- Use reactive programming patterns with Spring WebFlux
- Implement proper error handling with reactive streams
- Follow REST API conventions
- Use Lombok to reduce boilerplate code

## Key Technologies
- **Frontend**: Flutter, Provider, HTTP client, Material Design
- **Backend**: Spring Boot, Spring WebFlux, Netty, Maven, Lombok
- **Data Format**: JSON for API communication
- **Architecture**: Clean architecture with separation of concerns

## Development Best Practices
- Write comprehensive error handling for both Flutter and Java
- Implement proper CORS configuration for cross-origin requests
- Use reactive streams (Flux/Mono) in the backend
- Implement proper logging for debugging
- Follow cricket domain terminology accurately
- Ensure mock data is realistic and comprehensive

## API Design
- Use RESTful conventions
- Implement proper HTTP status codes
- Support real-time updates where applicable
- Design for mobile-first consumption
- Include proper CORS headers

When suggesting code changes or new features, consider both the Flutter frontend and Java backend implications.
