#!/usr/bin/env python3
"""
Cricket Backend Test Client

This script simulates a mobile app consuming the cricket backend API.
It tests:
1. Fetching matches from the API
2. Subscribing to match updates
3. Receiving real-time score and commentary updates via WebSocket
"""

import requests
import websocket
import json
import time
import threading
import sys
from colorama import Fore, Style, init

# Initialize colorama for colored output
init(autoreset=True)

class CricketAppSimulator:
    def __init__(self, base_url="http://localhost:8080"):
        self.base_url = base_url
        self.api_base = f"{base_url}/api/v1"
        self.ws_url = f"ws://localhost:8080/ws"
        self.client_id = None
        self.ws = None
        self.subscribed_matches = []
        self.running = False
        
    def log(self, message, color=Fore.WHITE):
        """Print colored log message"""
        timestamp = time.strftime("%H:%M:%S")
        print(f"{color}[{timestamp}] {message}{Style.RESET_ALL}")
        
    def test_connection(self):
        """Test if backend is reachable"""
        self.log("🔍 Testing backend connection...", Fore.YELLOW)
        try:
            response = requests.get(f"{self.api_base}/stats", timeout=5)
            if response.status_code == 200:
                stats = response.json()
                self.log("✅ Backend connection successful!", Fore.GREEN)
                self.log(f"📊 Stats: {stats['data']}", Fore.CYAN)
                return True
            else:
                self.log(f"❌ Backend returned status {response.status_code}", Fore.RED)
                return False
        except requests.exceptions.RequestException as e:
            self.log(f"❌ Failed to connect to backend: {e}", Fore.RED)
            return False
    
    def fetch_matches(self):
        """Fetch all matches from the API"""
        self.log("📱 Fetching matches...", Fore.YELLOW)
        try:
            response = requests.get(f"{self.api_base}/matches")
            if response.status_code == 200:
                matches = response.json()
                self.log(f"✅ Found {len(matches.get('data', []))} matches", Fore.GREEN)
                return matches.get('data', [])
            else:
                self.log(f"❌ Failed to fetch matches: {response.status_code}", Fore.RED)
                return []
        except requests.exceptions.RequestException as e:
            self.log(f"❌ Error fetching matches: {e}", Fore.RED)
            return []
    
    def fetch_live_matches(self):
        """Fetch live matches from the API"""
        self.log("🔴 Fetching live matches...", Fore.YELLOW)
        try:
            response = requests.get(f"{self.api_base}/matches/live")
            if response.status_code == 200:
                matches = response.json()
                live_matches = matches.get('data', [])
                self.log(f"✅ Found {len(live_matches)} live matches", Fore.GREEN)
                for match in live_matches:
                    self.log(f"🏏 {match.get('name', 'Unknown')} - {match.get('status', 'Unknown')}", Fore.CYAN)
                return live_matches
            else:
                self.log(f"❌ Failed to fetch live matches: {response.status_code}", Fore.RED)
                return []
        except requests.exceptions.RequestException as e:
            self.log(f"❌ Error fetching live matches: {e}", Fore.RED)
            return []
    
    def get_match_details(self, match_id):
        """Get detailed information about a specific match"""
        self.log(f"📋 Fetching details for match {match_id}...", Fore.YELLOW)
        try:
            response = requests.get(f"{self.api_base}/matches/{match_id}")
            if response.status_code == 200:
                match_data = response.json()
                self.log("✅ Match details fetched successfully", Fore.GREEN)
                return match_data.get('data')
            else:
                self.log(f"❌ Failed to fetch match details: {response.status_code}", Fore.RED)
                return None
        except requests.exceptions.RequestException as e:
            self.log(f"❌ Error fetching match details: {e}", Fore.RED)
            return None
    
    def get_scorecard(self, match_id):
        """Get scorecard for a specific match"""
        self.log(f"📊 Fetching scorecard for match {match_id}...", Fore.YELLOW)
        try:
            response = requests.get(f"{self.api_base}/matches/{match_id}/scorecard")
            if response.status_code == 200:
                scorecard = response.json()
                self.log("✅ Scorecard fetched successfully", Fore.GREEN)
                return scorecard.get('data')
            else:
                self.log(f"❌ Failed to fetch scorecard: {response.status_code}", Fore.RED)
                return None
        except requests.exceptions.RequestException as e:
            self.log(f"❌ Error fetching scorecard: {e}", Fore.RED)
            return None
    
    def get_commentary(self, match_id):
        """Get commentary for a specific match"""
        self.log(f"💬 Fetching commentary for match {match_id}...", Fore.YELLOW)
        try:
            response = requests.get(f"{self.api_base}/matches/{match_id}/commentary")
            if response.status_code == 200:
                commentary = response.json()
                self.log("✅ Commentary fetched successfully", Fore.GREEN)
                return commentary.get('data')
            else:
                self.log(f"❌ Failed to fetch commentary: {response.status_code}", Fore.RED)
                return None
        except requests.exceptions.RequestException as e:
            self.log(f"❌ Error fetching commentary: {e}", Fore.RED)
            return None
    
    def subscribe_to_match(self, match_id):
        """Subscribe to match updates via REST API"""
        self.log(f"🔔 Subscribing to match {match_id}...", Fore.YELLOW)
        try:
            params = {"client_id": self.client_id} if self.client_id else {}
            response = requests.post(f"{self.api_base}/matches/{match_id}/subscribe", params=params)
            if response.status_code == 200:
                sub_data = response.json()
                self.client_id = sub_data['data']['client_id']
                self.subscribed_matches.append(match_id)
                self.log(f"✅ Subscribed to match {match_id} with client ID: {self.client_id}", Fore.GREEN)
                return True
            else:
                self.log(f"❌ Failed to subscribe to match: {response.status_code}", Fore.RED)
                return False
        except requests.exceptions.RequestException as e:
            self.log(f"❌ Error subscribing to match: {e}", Fore.RED)
            return False
    
    def on_websocket_message(self, ws, message):
        """Handle incoming WebSocket messages"""
        try:
            data = json.loads(message)
            msg_type = data.get('type', 'unknown')
            
            if msg_type == 'match_update':
                match_data = data.get('data', {})
                match_id = match_data.get('id', 'unknown')
                status = match_data.get('status', 'unknown')
                self.log(f"🏏 Match Update [{match_id}]: {status}", Fore.MAGENTA)
                
            elif msg_type == 'score_update':
                score_data = data.get('data', {})
                match_id = score_data.get('match_id', 'unknown')
                score = score_data.get('current_score', 'N/A')
                self.log(f"📊 Score Update [{match_id}]: {score}", Fore.BLUE)
                
            elif msg_type == 'commentary_update':
                commentary_data = data.get('data', {})
                match_id = commentary_data.get('match_id', 'unknown')
                comment = commentary_data.get('comment', 'N/A')
                self.log(f"💬 Commentary [{match_id}]: {comment}", Fore.CYAN)
                
            elif msg_type == 'connection_ack':
                self.log("✅ WebSocket connection acknowledged", Fore.GREEN)
                
            else:
                self.log(f"📨 Received message: {message}", Fore.WHITE)
                
        except json.JSONDecodeError:
            self.log(f"❌ Invalid JSON received: {message}", Fore.RED)
    
    def on_websocket_error(self, ws, error):
        """Handle WebSocket errors"""
        self.log(f"❌ WebSocket error: {error}", Fore.RED)
    
    def on_websocket_close(self, ws, close_status_code, close_msg):
        """Handle WebSocket close"""
        self.log("🔌 WebSocket connection closed", Fore.YELLOW)
        self.running = False
    
    def on_websocket_open(self, ws):
        """Handle WebSocket open"""
        self.log("🔌 WebSocket connection established", Fore.GREEN)
        
        # Send initial message with client ID if available
        if self.client_id:
            init_msg = {
                "type": "init",
                "client_id": self.client_id
            }
            ws.send(json.dumps(init_msg))
            self.log(f"📤 Sent init message with client ID: {self.client_id}", Fore.CYAN)
    
    def connect_websocket(self):
        """Connect to WebSocket for real-time updates"""
        self.log("🔌 Connecting to WebSocket...", Fore.YELLOW)
        try:
            websocket.enableTrace(False)  # Set to True for debug
            self.ws = websocket.WebSocketApp(
                self.ws_url,
                on_open=self.on_websocket_open,
                on_message=self.on_websocket_message,
                on_error=self.on_websocket_error,
                on_close=self.on_websocket_close
            )
            
            # Start WebSocket in a separate thread
            self.running = True
            ws_thread = threading.Thread(target=self.ws.run_forever)
            ws_thread.daemon = True
            ws_thread.start()
            
            # Give WebSocket time to connect
            time.sleep(2)
            return True
            
        except Exception as e:
            self.log(f"❌ Failed to connect WebSocket: {e}", Fore.RED)
            return False
    
    def force_match_update(self, match_id):
        """Force update a match to simulate real-time data"""
        self.log(f"🔄 Forcing update for match {match_id}...", Fore.YELLOW)
        try:
            response = requests.post(f"{self.api_base}/matches/{match_id}/update")
            if response.status_code == 200:
                self.log("✅ Match update forced successfully", Fore.GREEN)
                return True
            else:
                self.log(f"❌ Failed to force match update: {response.status_code}", Fore.RED)
                return False
        except requests.exceptions.RequestException as e:
            self.log(f"❌ Error forcing match update: {e}", Fore.RED)
            return False
    
    def simulate_app_behavior(self):
        """Simulate typical app behavior"""
        self.log("🚀 Starting Cricket App Simulation...", Fore.GREEN)
        
        # Test backend connection
        if not self.test_connection():
            return False
        
        # Fetch all matches
        all_matches = self.fetch_matches()
        if not all_matches:
            self.log("⚠️  No matches found, continuing with live matches...", Fore.YELLOW)
        
        # Fetch live matches
        live_matches = self.fetch_live_matches()
        
        # Choose a match to monitor (prefer live, fallback to any match)
        target_match = None
        if live_matches:
            target_match = live_matches[0]
            self.log(f"🎯 Selected live match: {target_match.get('name', 'Unknown')}", Fore.GREEN)
        elif all_matches:
            target_match = all_matches[0]
            self.log(f"🎯 Selected match: {target_match.get('name', 'Unknown')}", Fore.GREEN)
        else:
            # Create a test match ID for demonstration - use a known ID from our test data
            target_match = {"id": "114064", "name": "Test Match"}
            self.log("🎯 Using test match ID 114064 for demonstration", Fore.YELLOW)
        
        if target_match:
            match_id = str(target_match.get('id', '114064'))
            
            # Get match details
            match_details = self.get_match_details(match_id)
            
            # Get scorecard
            scorecard = self.get_scorecard(match_id)
            
            # Get commentary
            commentary = self.get_commentary(match_id)
            
            # Subscribe to match updates
            if self.subscribe_to_match(match_id):
                # Connect to WebSocket
                if self.connect_websocket():
                    self.log("🎉 App simulation setup complete!", Fore.GREEN)
                    self.log("📱 App is now receiving real-time updates...", Fore.CYAN)
                    
                    # Simulate periodic interactions
                    for i in range(5):
                        time.sleep(10)
                        self.log(f"🔄 Periodic check #{i+1}", Fore.YELLOW)
                        
                        # Force match update to simulate new data
                        self.force_match_update(match_id)
                        
                        # Re-fetch data as app would do
                        if i % 2 == 0:
                            self.get_scorecard(match_id)
                        else:
                            self.get_commentary(match_id)
                    
                    self.log("✅ Simulation completed successfully!", Fore.GREEN)
                    return True
        
        self.log("❌ Simulation failed to complete", Fore.RED)
        return False
    
    def cleanup(self):
        """Clean up resources"""
        self.running = False
        if self.ws:
            self.ws.close()

def main():
    """Main function"""
    print(f"{Fore.GREEN}🏏 Cricket Backend Test Client{Style.RESET_ALL}")
    print(f"{Fore.CYAN}=" * 50 + Style.RESET_ALL)
    
    simulator = CricketAppSimulator()
    
    try:
        success = simulator.simulate_app_behavior()
        if success:
            print(f"\n{Fore.GREEN}🎉 All tests completed successfully!{Style.RESET_ALL}")
        else:
            print(f"\n{Fore.RED}❌ Some tests failed!{Style.RESET_ALL}")
            sys.exit(1)
    except KeyboardInterrupt:
        print(f"\n{Fore.YELLOW}⏹️  Test interrupted by user{Style.RESET_ALL}")
    except Exception as e:
        print(f"\n{Fore.RED}💥 Unexpected error: {e}{Style.RESET_ALL}")
        sys.exit(1)
    finally:
        simulator.cleanup()

if __name__ == "__main__":
    main()
