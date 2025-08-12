#!/usr/bin/env python3
"""
WebSocket Test Client

Tests real-time WebSocket functionality for cricket match updates.
"""

import websocket
import json
import time
import threading
import requests
from datetime import datetime

class WebSocketTest:
    def __init__(self, base_url="http://localhost:8080"):
        self.base_url = base_url
        self.api_base = f"{base_url}/api/v1"
        self.ws_url = f"ws://localhost:8080/ws"
        self.client_id = None
        self.ws = None
        self.messages_received = []
        self.connected = False
        
    def log(self, message):
        """Log with timestamp"""
        timestamp = datetime.now().strftime("%H:%M:%S")
        print(f"[{timestamp}] {message}")
    
    def on_message(self, ws, message):
        """Handle WebSocket messages"""
        try:
            data = json.loads(message)
            self.messages_received.append(data)
            
            msg_type = data.get('type', 'unknown')
            self.log(f"📨 Received: {msg_type}")
            
            if msg_type == 'match_update':
                match_data = data.get('data', {})
                self.log(f"   🏏 Match {match_data.get('id')}: {match_data.get('status')}")
            elif msg_type == 'score_update':
                score_data = data.get('data', {})
                self.log(f"   📊 Score: {score_data.get('current_score')}")
            elif msg_type == 'commentary_update':
                commentary = data.get('data', {})
                self.log(f"   💬 Commentary: {commentary.get('comment', '')[:50]}...")
            else:
                self.log(f"   📄 Data: {str(data)[:100]}...")
                
        except json.JSONDecodeError:
            self.log(f"❌ Invalid JSON: {message}")
    
    def on_error(self, ws, error):
        """Handle WebSocket errors"""
        self.log(f"❌ WebSocket error: {error}")
    
    def on_close(self, ws, close_status_code, close_msg):
        """Handle WebSocket close"""
        self.log("🔌 WebSocket closed")
        self.connected = False
    
    def on_open(self, ws):
        """Handle WebSocket open"""
        self.log("✅ WebSocket connected")
        self.connected = True
        
        # Send init message if we have client ID
        if self.client_id:
            init_msg = {"type": "init", "client_id": self.client_id}
            ws.send(json.dumps(init_msg))
            self.log(f"📤 Sent init with client ID: {self.client_id[:8]}...")
    
    def connect_websocket(self):
        """Connect to WebSocket"""
        self.log("🔌 Connecting to WebSocket...")
        
        websocket.enableTrace(False)
        self.ws = websocket.WebSocketApp(
            self.ws_url,
            on_open=self.on_open,
            on_message=self.on_message,
            on_error=self.on_error,
            on_close=self.on_close
        )
        
        # Start WebSocket in background thread
        ws_thread = threading.Thread(target=self.ws.run_forever)
        ws_thread.daemon = True
        ws_thread.start()
        
        # Wait for connection
        for i in range(10):
            if self.connected:
                return True
            time.sleep(0.5)
        
        return False
    
    def subscribe_to_match(self, match_id):
        """Subscribe to match updates"""
        self.log(f"🔔 Subscribing to match {match_id}...")
        
        try:
            response = requests.post(f"{self.api_base}/matches/{match_id}/subscribe")
            if response.status_code == 200:
                data = response.json()
                if data.get('success'):
                    self.client_id = data['data']['client_id']
                    self.log(f"✅ Subscribed with client ID: {self.client_id[:8]}...")
                    return True
            
            self.log(f"❌ Subscription failed: {response.status_code}")
            return False
            
        except Exception as e:
            self.log(f"❌ Subscription error: {e}")
            return False
    
    def force_match_update(self, match_id):
        """Force a match update to generate WebSocket messages"""
        self.log(f"🔄 Forcing update for match {match_id}...")
        
        try:
            response = requests.post(f"{self.api_base}/matches/{match_id}/update")
            if response.status_code == 200:
                self.log("✅ Update triggered")
                return True
            else:
                self.log(f"⚠️  Update failed: {response.status_code}")
                return False
        except Exception as e:
            self.log(f"❌ Update error: {e}")
            return False
    
    def test_websocket_flow(self):
        """Test complete WebSocket flow"""
        self.log("🚀 Starting WebSocket test...")
        
        # First get available matches to find a valid match ID
        try:
            response = requests.get(f"{self.base_url}/api/v1/matches")
            if response.status_code == 200:
                matches = response.json()
                if matches and len(matches) > 0:
                    match_id = str(matches[0].get('id'))
                    self.log(f"🔔 Found valid match ID: {match_id}")
                else:
                    self.log("⚠️ No matches available, using test match ID 114064...")
                    match_id = "114064"
            else:
                self.log("⚠️ Could not fetch matches, using test match ID 114064...")
                match_id = "114064"
        except Exception as e:
            self.log(f"⚠️ Error fetching matches: {e}, using test match ID 114064...")
            match_id = "114064"
        
        # Subscribe to match
        if not self.subscribe_to_match(match_id):
            return False
        
        # Connect WebSocket
        if not self.connect_websocket():
            self.log("❌ Failed to connect WebSocket")
            return False
        
        self.log("🎯 WebSocket connected, testing message flow...")
        
        # Test for 30 seconds
        start_time = time.time()
        update_count = 0
        
        while time.time() - start_time < 30:
            # Force update every 5 seconds
            if int(time.time() - start_time) % 5 == 0 and update_count < 5:
                self.force_match_update(match_id)
                update_count += 1
            
            time.sleep(1)
        
        # Close WebSocket
        if self.ws:
            self.ws.close()
        
        # Report results
        self.log(f"📊 Test completed. Received {len(self.messages_received)} messages")
        
        if self.messages_received:
            self.log("📋 Message types received:")
            msg_types = {}
            for msg in self.messages_received:
                msg_type = msg.get('type', 'unknown')
                msg_types[msg_type] = msg_types.get(msg_type, 0) + 1
            
            for msg_type, count in msg_types.items():
                self.log(f"   - {msg_type}: {count}")
            
            return True
        else:
            self.log("⚠️  No messages received")
            return False

def main():
    """Main function"""
    print("🔌 Cricket Backend WebSocket Test")
    print("=" * 40)
    
    tester = WebSocketTest()
    success = tester.test_websocket_flow()
    
    if success:
        print("\n🎉 WebSocket test completed successfully!")
    else:
        print("\n❌ WebSocket test failed!")
        exit(1)

if __name__ == "__main__":
    main()
