# 🐳 Docker Setup for InstaCric

## Docker Installation Required

To run InstaCric in Docker containers, you need to install Docker first.

### Install Docker Desktop for macOS

1. **Download Docker Desktop:**
   - Visit: https://docs.docker.com/desktop/install/mac-install/
   - Download Docker Desktop for Mac (Intel or Apple Silicon)

2. **Install Docker Desktop:**
   - Open the downloaded `.dmg` file
   - Drag Docker to Applications folder
   - Launch Docker Desktop
   - Follow the setup wizard

3. **Verify Installation:**
   ```bash
   docker --version
   docker-compose --version
   ```

## Running InstaCric with Docker

Once Docker is installed, you can run InstaCric easily:

### Option 1: Quick Start (Backend Only)
```bash
# Navigate to project directory
cd /Users/Brijesh/Documents/Github/instacric

# Run the Docker setup script
./docker-setup.sh
```

### Option 2: Manual Docker Commands
```bash
# Build the backend image
docker-compose build instacric-backend

# Start the backend service
docker-compose up -d instacric-backend

# Check if it's running
curl http://localhost:8080/actuator/health
```

### Option 3: Full Stack (Backend + Frontend Web)
```bash
# Build and start all services
docker-compose up -d

# Access the app
# Backend: http://localhost:8080
# Frontend Web: http://localhost:3000
```

## Alternative: Run JAR File Directly

If you prefer not to use Docker, you can run the backend directly:

```bash
# Build the JAR file
cd backend
mvn clean package

# Run the JAR file
java -jar target/instacric-backend-1.0.0.jar
```

## Docker Benefits

✅ **Consistent Environment**: Same environment across different machines  
✅ **Easy Deployment**: Simple container deployment  
✅ **Isolation**: No conflicts with other applications  
✅ **Scalability**: Easy to scale and manage  
✅ **Development**: Quick setup for team members  

## Available Services

- **Backend API**: `http://localhost:8080`
- **Health Check**: `http://localhost:8080/actuator/health`
- **Cricket APIs**: `http://localhost:8080/api/matches/*`
- **Frontend Web** (optional): `http://localhost:3000`

## Docker Commands Reference

```bash
# Start services
docker-compose up -d

# Stop services
docker-compose down

# View logs
docker-compose logs -f instacric-backend

# Rebuild and restart
docker-compose up -d --build

# Remove everything
docker-compose down -v --remove-orphans
```

## Next Steps

1. **Install Docker Desktop** from the link above
2. **Run the setup script**: `./docker-setup.sh`
3. **Test the API** in browser or with Flutter app
4. **Develop and iterate** with hot reload

The Docker setup will make it much easier to run and deploy your InstaCric application! 🚀
