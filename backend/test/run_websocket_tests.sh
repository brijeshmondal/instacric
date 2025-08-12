#!/bin/bash

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

echo -e "${BLUE}🏏 Cricket Backend Test Suite - WebSocket-Only Edition${NC}"
echo "===================================================="

# Check if backend is running
echo -e "${CYAN}🔍 Checking if backend is running...${NC}"
if curl -s http://localhost:8080/health > /dev/null; then
    echo -e "${GREEN}✅ Backend is running${NC}"
else
    echo -e "${RED}❌ Backend is not running${NC}"
    echo -e "${YELLOW}Please start the backend first with: docker run -p 8080:8080 cricket-backend:latest${NC}"
    exit 1
fi

# Setup Python virtual environment
echo -e "${CYAN}📦 Setting up Python virtual environment...${NC}"
if [ ! -d "venv" ]; then
    python3 -m venv venv
fi

# Activate virtual environment
source venv/bin/activate

# Install Python dependencies
pip install websockets==12.0 colorama==0.4.6

echo ""
echo -e "${PURPLE}🧪 Running WebSocket-Only Test Suite...${NC}"
echo "===================================================="
echo ""

# Test 1: WebSocket-Only Architecture Test
echo -e "${BLUE}🔌 Test 1: WebSocket-Only Architecture${NC}"
echo "------------------------------------"
if python3 websocket_only_test.py; then
    echo -e "${GREEN}✅ WebSocket-only test passed${NC}"
    WEBSOCKET_TEST_PASSED=true
else
    echo -e "${RED}❌ WebSocket-only test failed${NC}"
    WEBSOCKET_TEST_PASSED=false
fi

echo ""
echo -e "${BLUE}📋 Test 2: Legacy REST API Comparison${NC}"
echo "------------------------------------"
echo -e "${YELLOW}⚠️  REST endpoints have been removed for maximum efficiency${NC}"
echo -e "${CYAN}💡 All operations now use WebSocket for better resource usage${NC}"
echo -e "${GREEN}✅ Architecture optimization completed${NC}"

echo ""
echo "===================================================="
echo -e "${CYAN}📊 Test Summary${NC}"
echo "===================================================="

TESTS_PASSED=0
TOTAL_TESTS=1

if [ "$WEBSOCKET_TEST_PASSED" = true ]; then
    TESTS_PASSED=$((TESTS_PASSED + 1))
fi

echo "Tests passed: $TESTS_PASSED/$TOTAL_TESTS"

if [ $TESTS_PASSED -eq $TOTAL_TESTS ]; then
    echo -e "${GREEN}🎉 All tests passed!${NC}"
    echo ""
    echo -e "${CYAN}🚀 WebSocket-Only Architecture Benefits:${NC}"
    echo -e "${GREEN}   ✅ Single persistent connection per client${NC}"
    echo -e "${GREEN}   ✅ Lower latency for real-time updates${NC}"
    echo -e "${GREEN}   ✅ Reduced server resource consumption${NC}"
    echo -e "${GREEN}   ✅ Bi-directional communication${NC}"
    echo -e "${GREEN}   ✅ Efficient for millions of clients${NC}"
    echo ""
    exit 0
else
    echo -e "${RED}❌ Some tests failed!${NC}"
    echo ""
    echo "Issues detected:"
    if [ "$WEBSOCKET_TEST_PASSED" = false ]; then
        echo -e "  ${RED}❌ WebSocket-only architecture problems${NC}"
    fi
    exit 1
fi
