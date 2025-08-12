import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:instacric/models/match.dart';
import 'package:instacric/services/cricket_service.dart';
import 'package:instacric/widgets/match_card.dart';
import 'package:instacric/screens/match_detail_screen.dart';

class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key});

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen>
    with SingleTickerProviderStateMixin {
  late TabController _tabController;
  List<Match> liveMatches = [];
  List<Match> recentMatches = [];
  List<Match> upcomingMatches = [];
  bool isLoading = true;

  @override
  void initState() {
    super.initState();
    _tabController = TabController(length: 3, vsync: this);
    _loadMatches();
  }

  @override
  void dispose() {
    _tabController.dispose();
    super.dispose();
  }

  Future<void> _loadMatches() async {
    setState(() {
      isLoading = true;
    });

    final cricketService = Provider.of<CricketService>(context, listen: false);
    
    try {
      final futures = await Future.wait([
        cricketService.getLiveMatches(),
        cricketService.getRecentMatches(),
        cricketService.getUpcomingMatches(),
      ]);

      setState(() {
        liveMatches = futures[0];
        recentMatches = futures[1];
        upcomingMatches = futures[2];
        isLoading = false;
      });
    } catch (e) {
      setState(() {
        isLoading = false;
      });
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Error loading matches: $e')),
        );
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Row(
          children: [
            Icon(Icons.sports_cricket, color: Colors.white),
            SizedBox(width: 8),
            Text(
              'InstaCric',
              style: TextStyle(
                fontWeight: FontWeight.bold,
                fontSize: 24,
              ),
            ),
          ],
        ),
        actions: [
          IconButton(
            icon: const Icon(Icons.refresh),
            onPressed: _loadMatches,
          ),
        ],
        bottom: TabBar(
          controller: _tabController,
          tabs: const [
            Tab(
              icon: Icon(Icons.circle, color: Colors.red, size: 12),
              text: 'Live',
            ),
            Tab(
              icon: Icon(Icons.history),
              text: 'Recent',
            ),
            Tab(
              icon: Icon(Icons.schedule),
              text: 'Upcoming',
            ),
          ],
          indicatorColor: Colors.white,
          labelColor: Colors.white,
          unselectedLabelColor: Colors.white70,
        ),
      ),
      body: isLoading
          ? const Center(child: CircularProgressIndicator())
          : TabBarView(
              controller: _tabController,
              children: [
                _buildMatchList(liveMatches, 'No live matches'),
                _buildMatchList(recentMatches, 'No recent matches'),
                _buildMatchList(upcomingMatches, 'No upcoming matches'),
              ],
            ),
    );
  }

  Widget _buildMatchList(List<Match> matches, String emptyMessage) {
    if (matches.isEmpty) {
      return Center(
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Icon(
              Icons.sports_cricket,
              size: 64,
              color: Colors.grey[400],
            ),
            const SizedBox(height: 16),
            Text(
              emptyMessage,
              style: TextStyle(
                fontSize: 18,
                color: Colors.grey[600],
              ),
            ),
          ],
        ),
      );
    }

    return RefreshIndicator(
      onRefresh: _loadMatches,
      child: ListView.builder(
        padding: const EdgeInsets.all(16),
        itemCount: matches.length,
        itemBuilder: (context, index) {
          final match = matches[index];
          return MatchCard(
            match: match,
            onTap: () {
              Navigator.push(
                context,
                MaterialPageRoute(
                  builder: (context) => MatchDetailScreen(matchId: match.id),
                ),
              );
            },
          );
        },
      ),
    );
  }
}
