import 'dart:async';
import 'dart:convert';
import 'package:http/http.dart' as http;
import 'package:instacric/models/match.dart';

class CricketService {
  static const String baseUrl = 'http://localhost:8080/api';
  
  Future<List<Match>> getLiveMatches() async {
    try {
      final response = await http.get(
        Uri.parse('$baseUrl/matches/live'),
        headers: {'Content-Type': 'application/json'},
      );
      
      if (response.statusCode == 200) {
        final List<dynamic> jsonData = json.decode(response.body);
        return jsonData.map((json) => Match.fromJson(json)).toList();
      } else {
        throw Exception('Failed to load live matches');
      }
    } catch (e) {
      // Return mock data if backend is not available
      return _getMockLiveMatches();
    }
  }

  Future<List<Match>> getRecentMatches() async {
    try {
      final response = await http.get(
        Uri.parse('$baseUrl/matches/recent'),
        headers: {'Content-Type': 'application/json'},
      );
      
      if (response.statusCode == 200) {
        final List<dynamic> jsonData = json.decode(response.body);
        return jsonData.map((json) => Match.fromJson(json)).toList();
      } else {
        throw Exception('Failed to load recent matches');
      }
    } catch (e) {
      // Return mock data if backend is not available
      return _getMockRecentMatches();
    }
  }

  Future<List<Match>> getUpcomingMatches() async {
    try {
      final response = await http.get(
        Uri.parse('$baseUrl/matches/upcoming'),
        headers: {'Content-Type': 'application/json'},
      );
      
      if (response.statusCode == 200) {
        final List<dynamic> jsonData = json.decode(response.body);
        return jsonData.map((json) => Match.fromJson(json)).toList();
      } else {
        throw Exception('Failed to load upcoming matches');
      }
    } catch (e) {
      // Return mock data if backend is not available
      return _getMockUpcomingMatches();
    }
  }

  Future<Match> getMatchDetails(String matchId) async {
    try {
      final response = await http.get(
        Uri.parse('$baseUrl/matches/$matchId'),
        headers: {'Content-Type': 'application/json'},
      );
      
      if (response.statusCode == 200) {
        final Map<String, dynamic> jsonData = json.decode(response.body);
        return Match.fromJson(jsonData);
      } else {
        throw Exception('Failed to load match details');
      }
    } catch (e) {
      // Return mock data if backend is not available
      return _getMockMatchDetails(matchId);
    }
  }

  // Mock data methods
  List<Match> _getMockLiveMatches() {
    return [
      Match(
        id: '1',
        team1: 'India',
        team2: 'Australia',
        team1Flag: '🇮🇳',
        team2Flag: '🇦🇺',
        status: 'Live',
        venue: 'Melbourne Cricket Ground',
        matchType: 'ODI',
        team1Score: Score(runs: 245, wickets: 4, overs: 45.2, runRate: '5.45'),
        team2Score: Score(runs: 89, wickets: 2, overs: 15.4, runRate: '5.68'),
        liveText: 'IND need 157 runs from 204 balls',
        isLive: true,
      ),
      Match(
        id: '2',
        team1: 'England',
        team2: 'Pakistan',
        team1Flag: '🏴󠁧󠁢󠁥󠁮󠁧󠁿',
        team2Flag: '🇵🇰',
        status: 'Live',
        venue: 'Lords, London',
        matchType: 'Test',
        team1Score: Score(runs: 387, wickets: 8, overs: 98.5),
        team2Score: Score(runs: 156, wickets: 3, overs: 42.1),
        liveText: 'PAK trail by 231 runs',
        isLive: true,
      ),
    ];
  }

  List<Match> _getMockRecentMatches() {
    return [
      Match(
        id: '3',
        team1: 'South Africa',
        team2: 'New Zealand',
        team1Flag: '🇿🇦',
        team2Flag: '🇳🇿',
        status: 'Completed',
        venue: 'Cape Town',
        matchType: 'T20I',
        team1Score: Score(runs: 178, wickets: 6, overs: 20.0),
        team2Score: Score(runs: 182, wickets: 4, overs: 19.3),
        result: 'New Zealand won by 6 wickets',
        isLive: false,
      ),
      Match(
        id: '4',
        team1: 'Sri Lanka',
        team2: 'Bangladesh',
        team1Flag: '🇱🇰',
        team2Flag: '🇧🇩',
        status: 'Completed',
        venue: 'Colombo',
        matchType: 'ODI',
        team1Score: Score(runs: 275, wickets: 7, overs: 50.0),
        team2Score: Score(runs: 223, wickets: 10, overs: 45.2),
        result: 'Sri Lanka won by 52 runs',
        isLive: false,
      ),
    ];
  }

  List<Match> _getMockUpcomingMatches() {
    return [
      Match(
        id: '5',
        team1: 'West Indies',
        team2: 'Ireland',
        team1Flag: '🇼🇸',
        team2Flag: '🇮🇪',
        status: 'Upcoming',
        venue: 'Bridgetown, Barbados',
        matchType: 'T20I',
        liveText: 'Match starts at 7:30 PM IST',
        isLive: false,
      ),
      Match(
        id: '6',
        team1: 'Afghanistan',
        team2: 'Zimbabwe',
        team1Flag: '🇦🇫',
        team2Flag: '🇿🇼',
        status: 'Upcoming',
        venue: 'Sharjah Cricket Stadium',
        matchType: 'ODI',
        liveText: 'Match starts at 3:30 PM IST',
        isLive: false,
      ),
    ];
  }

  Match _getMockMatchDetails(String matchId) {
    return _getMockLiveMatches().firstWhere(
      (match) => match.id == matchId,
      orElse: () => _getMockRecentMatches().first,
    );
  }
}
