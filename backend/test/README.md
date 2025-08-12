# Cricket Backend Test Suite

This directory contains test scripts that simulate mobile apps consuming the cricket backend API.

## Test Files

### 1. `simple_test.py`
Basic API functionality test that validates:
- All REST endpoints (matches, teams, series, etc.)
- Static data refresh functionality
- Match subscription/unsubscription
- Error handling

### 2. `websocket_test.py`
WebSocket functionality test that validates:
- WebSocket connection establishment
- Real-time message receiving
- Match subscription via WebSocket
- Message types (match updates, scores, commentary)

### 3. `cricket_app_simulator.py`
Complete app simulation that:
- Fetches matches and selects one to monitor
- Subscribes to match updates
- Maintains WebSocket connection for real-time updates
- Simulates typical app behavior patterns
- Includes colored output for better visualization

### 4. `run_tests.sh`
Automated test runner that:
- Checks if backend is running
- Sets up Python environment
- Runs all tests in sequence
- Provides comprehensive test summary

## Setup and Usage

### Prerequisites
- Backend running on `http://localhost:8080`
- Python 3.x installed
- Internet connection (for installing Python packages)

### Running Tests

#### Quick Start
```bash
cd /path/to/backend/test
chmod +x run_tests.sh
./run_tests.sh
```

#### Individual Tests
```bash
# Install dependencies first
pip install -r requirements.txt

# Run basic API test
python3 simple_test.py

# Run WebSocket test
python3 websocket_test.py

# Run full app simulation
python3 cricket_app_simulator.py
```

## What the Tests Validate

### API Functionality
- ✅ Backend connectivity and health
- ✅ Match data retrieval (all matches, live matches)
- ✅ Match details, scorecard, and commentary endpoints
- ✅ Team, series, and tournament data
- ✅ Static data refresh mechanism
- ✅ Match subscription system

### Real-time Features
- ✅ WebSocket connection establishment
- ✅ Real-time match updates
- ✅ Score update broadcasts
- ✅ Commentary update broadcasts
- ✅ Client ID management
- ✅ Message acknowledgment

### App Simulation
- ✅ Typical mobile app usage patterns
- ✅ Periodic data refreshing
- ✅ Real-time update handling
- ✅ Error recovery and fallback behavior
- ✅ Resource cleanup

## Test Output

The tests provide colored, timestamped output showing:
- 🔍 Connection tests
- 📡 API endpoint validation
- 🔄 Data refresh operations
- 🔌 WebSocket connectivity
- 📨 Real-time message handling
- 📊 Statistics and summaries

## Troubleshooting

### Backend Not Running
```
❌ Backend is not running on localhost:8080
```
**Solution**: Start the backend container:
```bash
docker run -d -p 8080:8080 cricket-backend:static-complete
```

### Python Dependencies Missing
```
❌ Module not found: requests/websocket-client/colorama
```
**Solution**: Install dependencies:
```bash
pip install -r requirements.txt
```

### WebSocket Connection Failed
```
❌ WebSocket error: Connection refused
```
**Solution**: 
1. Ensure backend is running and healthy
2. Check if port 8080 is accessible
3. Verify no firewall blocking WebSocket connections

### API Endpoints Failing
```
❌ HTTP 500/404 errors on API calls
```
**Solution**:
1. Check backend logs for errors
2. Verify static data has been loaded
3. Try forcing static data refresh: `POST /api/v1/static-data/refresh`

## Expected Results

When all tests pass, you should see:
```
🎉 All tests passed!

The cricket backend is working correctly:
  ✅ API endpoints are functional
  ✅ WebSocket real-time updates work
  ✅ Static data caching is operational
  ✅ Match subscription system works
```

This validates that your cricket backend is ready for production use with mobile apps!
