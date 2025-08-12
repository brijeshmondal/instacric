class Match {
  final String id;
  final String team1;
  final String team2;
  final String team1Flag;
  final String team2Flag;
  final String status;
  final String venue;
  final String matchType;
  final String? result;
  final Score? team1Score;
  final Score? team2Score;
  final String? liveText;
  final bool isLive;

  Match({
    required this.id,
    required this.team1,
    required this.team2,
    required this.team1Flag,
    required this.team2Flag,
    required this.status,
    required this.venue,
    required this.matchType,
    this.result,
    this.team1Score,
    this.team2Score,
    this.liveText,
    required this.isLive,
  });

  factory Match.fromJson(Map<String, dynamic> json) {
    return Match(
      id: json['id'] ?? '',
      team1: json['team1'] ?? '',
      team2: json['team2'] ?? '',
      team1Flag: json['team1Flag'] ?? '',
      team2Flag: json['team2Flag'] ?? '',
      status: json['status'] ?? '',
      venue: json['venue'] ?? '',
      matchType: json['matchType'] ?? '',
      result: json['result'],
      team1Score: json['team1Score'] != null 
          ? Score.fromJson(json['team1Score']) 
          : null,
      team2Score: json['team2Score'] != null 
          ? Score.fromJson(json['team2Score']) 
          : null,
      liveText: json['liveText'],
      isLive: json['isLive'] ?? false,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'team1': team1,
      'team2': team2,
      'team1Flag': team1Flag,
      'team2Flag': team2Flag,
      'status': status,
      'venue': venue,
      'matchType': matchType,
      'result': result,
      'team1Score': team1Score?.toJson(),
      'team2Score': team2Score?.toJson(),
      'liveText': liveText,
      'isLive': isLive,
    };
  }
}

class Score {
  final int runs;
  final int wickets;
  final double overs;
  final int? target;
  final String? runRate;

  Score({
    required this.runs,
    required this.wickets,
    required this.overs,
    this.target,
    this.runRate,
  });

  factory Score.fromJson(Map<String, dynamic> json) {
    return Score(
      runs: json['runs'] ?? 0,
      wickets: json['wickets'] ?? 0,
      overs: (json['overs'] ?? 0).toDouble(),
      target: json['target'],
      runRate: json['runRate'],
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'runs': runs,
      'wickets': wickets,
      'overs': overs,
      'target': target,
      'runRate': runRate,
    };
  }

  String get scoreText => '$runs/$wickets ($overs ov)';
}
