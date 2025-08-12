#!/usr/bin/env python3
"""
Simple Cricket App Test

A lightweight test script that focuses on core API functionality.
"""

import requests
import json
import time

class SimpleCricketTest:
    def __init__(self, base_url="http://localhost:8080"):
        self.base_url = base_url
        self.api_base = f"{base_url}/api/v1"
    
    def test_basic_endpoints(self):
        """Test basic API endpoints"""
        print("🔍 Testing basic API endpoints...")
        
        endpoints = [
            ("/stats", "Backend Statistics"),
            ("/matches", "All Matches"),
            ("/matches/live", "Live Matches"),
            ("/series", "Series"),
            ("/teams", "Teams"),
            ("/tournaments", "Tournaments")
        ]
        
        results = {}
        
        for endpoint, name in endpoints:
            try:
                print(f"  📡 Testing {name}...")
                response = requests.get(f"{self.api_base}{endpoint}", timeout=5)
                
                if response.status_code == 200:
                    data = response.json()
                    if data.get('success'):
                        count = len(data.get('data', []))
                        print(f"    ✅ {name}: {count} items")
                        results[endpoint] = {"status": "success", "count": count}
                    else:
                        print(f"    ⚠️  {name}: API returned success=false")
                        results[endpoint] = {"status": "api_error", "error": data.get('error')}
                else:
                    print(f"    ❌ {name}: HTTP {response.status_code}")
                    results[endpoint] = {"status": "http_error", "code": response.status_code}
                    
            except requests.exceptions.RequestException as e:
                print(f"    💥 {name}: Connection error - {e}")
                results[endpoint] = {"status": "connection_error", "error": str(e)}
        
        return results
    
    def test_static_data_refresh(self):
        """Test static data refresh functionality"""
        print("\n🔄 Testing static data refresh...")
        
        try:
            # Get current static data info
            response = requests.get(f"{self.api_base}/stats")
            if response.status_code == 200:
                stats = response.json()
                static_info = stats.get('data', {}).get('static_data', {})
                print(f"  📊 Current static data age: {static_info.get('hours_since_update', 'unknown')} hours")
            
            # Force refresh
            print("  🔄 Triggering static data refresh...")
            response = requests.post(f"{self.api_base}/static-data/refresh", timeout=30)
            
            if response.status_code == 200:
                result = response.json()
                if result.get('success'):
                    print("    ✅ Static data refresh successful")
                    refresh_info = result.get('data', {})
                    print(f"    📊 Last update: {refresh_info.get('last_update', 'unknown')}")
                    return True
                else:
                    print(f"    ❌ Refresh failed: {result.get('error', 'unknown')}")
            else:
                print(f"    ❌ HTTP error: {response.status_code}")
                
        except requests.exceptions.RequestException as e:
            print(f"    💥 Connection error: {e}")
        
        return False
    
    def test_match_operations(self):
        """Test match-specific operations"""
        print("\n🏏 Testing match operations...")
        
        # Get matches first
        try:
            response = requests.get(f"{self.api_base}/matches")
            if response.status_code == 200:
                matches_data = response.json()
                matches = matches_data.get('data', [])
                
                if matches:
                    # Test with first match
                    match_id = str(matches[0].get('id', '1'))
                    match_name = matches[0].get('name', 'Unknown')
                    print(f"  🎯 Testing with match: {match_name} (ID: {match_id})")
                    
                    # Test match details
                    self._test_match_endpoint(match_id, "", "Match Details")
                    
                    # Test scorecard
                    self._test_match_endpoint(match_id, "/scorecard", "Scorecard")
                    
                    # Test commentary
                    self._test_match_endpoint(match_id, "/commentary", "Commentary")
                    
                    # Test subscription
                    self._test_match_subscription(match_id)
                    
                else:
                    # Test with dummy match ID
                    print("  ⚠️  No matches found, testing with dummy ID...")
                    self._test_match_endpoint("1", "", "Match Details (dummy)")
                    
            else:
                print(f"  ❌ Failed to get matches: HTTP {response.status_code}")
                
        except requests.exceptions.RequestException as e:
            print(f"  💥 Error getting matches: {e}")
    
    def _test_match_endpoint(self, match_id, suffix, name):
        """Test a specific match endpoint"""
        try:
            url = f"{self.api_base}/matches/{match_id}{suffix}"
            response = requests.get(url, timeout=10)
            
            if response.status_code == 200:
                data = response.json()
                if data.get('success'):
                    print(f"    ✅ {name}: Success")
                else:
                    print(f"    ⚠️  {name}: API error - {data.get('error', 'unknown')}")
            elif response.status_code == 404:
                print(f"    ⚠️  {name}: Not found (expected for test data)")
            else:
                print(f"    ❌ {name}: HTTP {response.status_code}")
                
        except requests.exceptions.RequestException as e:
            print(f"    💥 {name}: Connection error")
    
    def _test_match_subscription(self, match_id):
        """Test match subscription"""
        try:
            print(f"    🔔 Testing subscription to match {match_id}...")
            response = requests.post(f"{self.api_base}/matches/{match_id}/subscribe", timeout=10)
            
            if response.status_code == 200:
                data = response.json()
                if data.get('success'):
                    client_id = data.get('data', {}).get('client_id')
                    print(f"      ✅ Subscription successful (Client ID: {client_id[:8]}...)")
                    
                    # Test unsubscribe
                    time.sleep(1)
                    unsub_response = requests.delete(
                        f"{self.api_base}/matches/{match_id}/subscribe",
                        params={"client_id": client_id},
                        timeout=10
                    )
                    
                    if unsub_response.status_code == 200:
                        print("      ✅ Unsubscription successful")
                    else:
                        print(f"      ⚠️  Unsubscription failed: HTTP {unsub_response.status_code}")
                        
                else:
                    print(f"      ❌ Subscription failed: {data.get('error', 'unknown')}")
            else:
                print(f"      ❌ Subscription failed: HTTP {response.status_code}")
                
        except requests.exceptions.RequestException as e:
            print(f"      💥 Subscription error: {e}")
    
    def run_tests(self):
        """Run all tests"""
        print("🏏 Cricket Backend Simple Test")
        print("=" * 40)
        
        # Test basic endpoints
        endpoint_results = self.test_basic_endpoints()
        
        # Test static data refresh
        refresh_success = self.test_static_data_refresh()
        
        # Test match operations
        self.test_match_operations()
        
        # Summary
        print("\n📋 Test Summary:")
        print("=" * 40)
        
        success_count = sum(1 for result in endpoint_results.values() if result.get('status') == 'success')
        total_endpoints = len(endpoint_results)
        
        print(f"  📡 API Endpoints: {success_count}/{total_endpoints} successful")
        print(f"  🔄 Static Data Refresh: {'✅' if refresh_success else '❌'}")
        
        if success_count == total_endpoints and refresh_success:
            print(f"\n🎉 All tests passed!")
            return True
        else:
            print(f"\n⚠️  Some tests failed or had issues")
            return False

def main():
    """Main function"""
    tester = SimpleCricketTest()
    success = tester.run_tests()
    
    if not success:
        exit(1)

if __name__ == "__main__":
    main()
