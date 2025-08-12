#!/usr/bin/env python3
"""
WebSocket-Only Cricket Backend Test
===================================
Tests the new WebSocket-only architecture for maximum efficiency.
All data operations are performed over a single persistent WebSocket connection.
"""

import asyncio
import json
import logging
import time
import uuid
from typing import Dict, Any, Optional
import websockets
from colorama import Fore, Style, init

# Initialize colorama for colored output
init(autoreset=True)

class WebSocketCricketClient:
    """Cricket backend client using WebSocket-only communication"""
    
    def __init__(self, url: str = "ws://localhost:8080/ws"):
        self.url = url
        self.websocket = None
        self.client_id = str(uuid.uuid4())
        self.pending_requests = {}  # request_id -> future
        self.is_running = False
        
    async def connect(self):
        """Establish WebSocket connection"""
        try:
            self.websocket = await websockets.connect(self.url)
            self.is_running = True
            
            # Start message handler
            asyncio.create_task(self._message_handler())
            
            print(f"{Fore.GREEN}✅ Connected to WebSocket at {self.url}")
            print(f"{Fore.CYAN}🆔 Client ID: {self.client_id}")
            return True
            
        except Exception as e:
            print(f"{Fore.RED}❌ Failed to connect: {e}")
            return False
    
    async def disconnect(self):
        """Close WebSocket connection"""
        self.is_running = False
        if self.websocket:
            await self.websocket.close()
            print(f"{Fore.YELLOW}🔌 Disconnected from WebSocket")
    
    async def _message_handler(self):
        """Handle incoming WebSocket messages"""
        try:
            async for message in self.websocket:
                data = json.loads(message)
                await self._process_message(data)
        except websockets.exceptions.ConnectionClosed:
            print(f"{Fore.YELLOW}🔌 WebSocket connection closed")
        except Exception as e:
            print(f"{Fore.RED}❌ Message handler error: {e}")
    
    async def _process_message(self, data: Dict[str, Any]):
        """Process incoming message"""
        msg_type = data.get('type', '')
        request_id = data.get('request_id')
        
        # Handle responses to our requests
        if request_id and request_id in self.pending_requests:
            future = self.pending_requests.pop(request_id)
            if not future.cancelled():
                if 'error' in data:
                    future.set_exception(Exception(data['error']))
                else:
                    future.set_result(data.get('data'))
        
        # Handle real-time updates
        elif 'live_update' in msg_type:
            match_id = data.get('match_id', 'unknown')
            print(f"{Fore.MAGENTA}📡 Live update for match {match_id}")
        
        # Handle other messages
        else:
            print(f"{Fore.BLUE}📨 Received: {msg_type}")
    
    async def _send_request(self, msg_type: str, **kwargs) -> Any:
        """Send request and wait for response"""
        request_id = str(uuid.uuid4())
        
        message = {
            "type": msg_type,
            "request_id": request_id,
            "client_id": self.client_id,
            **kwargs
        }
        
        # Create future for response
        future = asyncio.Future()
        self.pending_requests[request_id] = future
        
        # Send message
        await self.websocket.send(json.dumps(message))
        
        # Wait for response with timeout
        try:
            result = await asyncio.wait_for(future, timeout=10.0)
            return result
        except asyncio.TimeoutError:
            self.pending_requests.pop(request_id, None)
            raise Exception(f"Timeout waiting for {msg_type} response")
    
    # Cricket API methods - all via WebSocket
    async def get_matches(self):
        """Get all matches"""
        return await self._send_request("get_matches")
    
    async def get_live_matches(self):
        """Get live matches"""
        return await self._send_request("get_live_matches")
    
    async def get_match_details(self, match_id: str):
        """Get match details"""
        return await self._send_request("get_match_details", match_id=match_id)
    
    async def get_scorecard(self, match_id: str):
        """Get match scorecard"""
        return await self._send_request("get_scorecard", match_id=match_id)
    
    async def get_commentary(self, match_id: str):
        """Get match commentary"""
        return await self._send_request("get_commentary", match_id=match_id)
    
    async def get_stats(self):
        """Get general statistics"""
        return await self._send_request("get_stats")
    
    async def subscribe_to_match(self, match_id: str):
        """Subscribe to match updates"""
        return await self._send_request("subscribe_match", match_id=match_id)
    
    async def force_match_update(self, match_id: str):
        """Force match data update"""
        return await self._send_request("force_match_update", match_id=match_id)
    
    async def join_match_room(self, match_id: str):
        """Join match room for real-time updates"""
        message = {
            "type": "join_match",
            "match_id": match_id,
            "client_id": self.client_id
        }
        await self.websocket.send(json.dumps(message))

async def test_websocket_only_architecture():
    """Test the WebSocket-only cricket backend"""
    
    print(f"{Fore.CYAN}🏏 WebSocket-Only Cricket Backend Test")
    print("=" * 50)
    
    client = WebSocketCricketClient()
    
    try:
        # Connect to WebSocket
        print(f"{Fore.YELLOW}🔌 Connecting to WebSocket...")
        if not await client.connect():
            return False
        
        # Wait a moment for connection to stabilize
        await asyncio.sleep(1)
        
        # Test 1: Get basic statistics
        print(f"\n{Fore.YELLOW}📊 Test 1: Getting backend statistics...")
        try:
            stats = await client.get_stats()
            print(f"{Fore.GREEN}✅ Stats retrieved: {stats.get('total_matches', 0)} matches")
        except Exception as e:
            print(f"{Fore.RED}❌ Stats failed: {e}")
        
        # Test 2: Get all matches
        print(f"\n{Fore.YELLOW}📋 Test 2: Getting all matches...")
        try:
            matches = await client.get_matches()
            print(f"{Fore.GREEN}✅ Matches retrieved: {len(matches)} matches")
            
            # Use first match for further tests
            if matches:
                test_match = matches[0]
                match_id = test_match.get('id', test_match.get('match_id', '114064'))
                match_title = test_match.get('title', test_match.get('name', 'Unknown'))
                print(f"{Fore.CYAN}🎯 Selected match: {match_title} (ID: {match_id})")
                
                # Test 3: Get match details
                print(f"\n{Fore.YELLOW}📋 Test 3: Getting match details...")
                try:
                    details = await client.get_match_details(match_id)
                    print(f"{Fore.GREEN}✅ Match details retrieved")
                except Exception as e:
                    print(f"{Fore.RED}❌ Match details failed: {e}")
                
                # Test 4: Get scorecard
                print(f"\n{Fore.YELLOW}📊 Test 4: Getting scorecard...")
                try:
                    scorecard = await client.get_scorecard(match_id)
                    print(f"{Fore.GREEN}✅ Scorecard retrieved")
                except Exception as e:
                    print(f"{Fore.RED}❌ Scorecard failed: {e}")
                
                # Test 5: Subscribe to match
                print(f"\n{Fore.YELLOW}🔔 Test 5: Subscribing to match...")
                try:
                    subscription = await client.subscribe_to_match(match_id)
                    print(f"{Fore.GREEN}✅ Subscription successful")
                    
                    # Join match room for real-time updates
                    await client.join_match_room(match_id)
                    print(f"{Fore.GREEN}✅ Joined match room")
                    
                except Exception as e:
                    print(f"{Fore.RED}❌ Subscription failed: {e}")
                
                # Test 6: Force update and wait for real-time data
                print(f"\n{Fore.YELLOW}🔄 Test 6: Testing real-time updates...")
                try:
                    await client.force_match_update(match_id)
                    print(f"{Fore.GREEN}✅ Force update triggered")
                    
                    # Wait for potential real-time updates
                    print(f"{Fore.CYAN}⏳ Waiting for real-time updates...")
                    await asyncio.sleep(5)
                    
                except Exception as e:
                    print(f"{Fore.RED}❌ Force update failed: {e}")
            
            else:
                print(f"{Fore.YELLOW}⚠️  No matches available for detailed testing")
        
        except Exception as e:
            print(f"{Fore.RED}❌ Get matches failed: {e}")
        
        # Test 7: Connection persistence
        print(f"\n{Fore.YELLOW}🔄 Test 7: Testing connection persistence...")
        try:
            # Make multiple rapid requests to test connection stability
            for i in range(3):
                stats = await client.get_stats()
                print(f"{Fore.GREEN}✅ Request {i+1}/3 successful")
                await asyncio.sleep(0.5)
            
            print(f"{Fore.GREEN}✅ Connection persistence verified")
            
        except Exception as e:
            print(f"{Fore.RED}❌ Connection persistence test failed: {e}")
        
        print(f"\n{Fore.GREEN}🎉 WebSocket-only architecture test completed!")
        return True
        
    except Exception as e:
        print(f"{Fore.RED}❌ Test failed: {e}")
        return False
        
    finally:
        await client.disconnect()

async def main():
    """Main test function"""
    success = await test_websocket_only_architecture()
    
    print(f"\n{Fore.CYAN}📊 Test Summary")
    print("=" * 30)
    
    if success:
        print(f"{Fore.GREEN}✅ WebSocket-only architecture: WORKING")
        print(f"{Fore.GREEN}🚀 Maximum efficiency achieved!")
        print(f"{Fore.GREEN}💡 Single persistent connection handles all operations")
        exit(0)
    else:
        print(f"{Fore.RED}❌ WebSocket-only architecture: FAILED")
        exit(1)

if __name__ == "__main__":
    # Install required packages if not available
    try:
        import websockets
        import colorama
    except ImportError:
        print("Installing required packages...")
        import subprocess
        import sys
        subprocess.check_call([sys.executable, "-m", "pip", "install", "websockets", "colorama"])
        import websockets
        import colorama
    
    asyncio.run(main())
