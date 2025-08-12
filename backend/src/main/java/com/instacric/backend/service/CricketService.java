package com.instacric.backend.service;

import com.instacric.backend.model.Match;
import com.instacric.backend.model.Score;
import org.springframework.stereotype.Service;
import reactor.core.publisher.Flux;
import reactor.core.publisher.Mono;

import java.util.Arrays;
import java.util.List;
import java.util.Random;

@Service
public class CricketService {

    private final Random random = new Random();

    public Flux<Match> getLiveMatches() {
        return Flux.fromIterable(createMockLiveMatches());
    }

    public Flux<Match> getRecentMatches() {
        return Flux.fromIterable(createMockRecentMatches());
    }

    public Flux<Match> getUpcomingMatches() {
        return Flux.fromIterable(createMockUpcomingMatches());
    }

    public Mono<Match> getMatchById(String matchId) {
        List<Match> allMatches = Arrays.asList(
            createMockLiveMatches().toArray(new Match[0])
        );
        allMatches.addAll(createMockRecentMatches());
        allMatches.addAll(createMockUpcomingMatches());
        
        return Mono.justOrEmpty(
            allMatches.stream()
                .filter(match -> match.getId().equals(matchId))
                .findFirst()
        );
    }

    private List<Match> createMockLiveMatches() {
        return Arrays.asList(
            Match.builder()
                .id("1")
                .team1("India")
                .team2("Australia")
                .team1Flag("🇮🇳")
                .team2Flag("🇦🇺")
                .status("Live")
                .venue("Melbourne Cricket Ground")
                .matchType("ODI")
                .team1Score(Score.builder()
                    .runs(245 + random.nextInt(20))
                    .wickets(4)
                    .overs(45.2)
                    .runRate("5.45")
                    .build())
                .team2Score(Score.builder()
                    .runs(89 + random.nextInt(30))
                    .wickets(2)
                    .overs(15.4)
                    .runRate("5.68")
                    .build())
                .liveText("IND need 157 runs from 204 balls")
                .isLive(true)
                .build(),
                
            Match.builder()
                .id("2")
                .team1("England")
                .team2("Pakistan")
                .team1Flag("🏴󠁧󠁢󠁥󠁮󠁧󠁿")
                .team2Flag("🇵🇰")
                .status("Live")
                .venue("Lords, London")
                .matchType("Test")
                .team1Score(Score.builder()
                    .runs(387)
                    .wickets(8)
                    .overs(98.5)
                    .build())
                .team2Score(Score.builder()
                    .runs(156 + random.nextInt(40))
                    .wickets(3)
                    .overs(42.1)
                    .build())
                .liveText("PAK trail by 231 runs")
                .isLive(true)
                .build()
        );
    }

    private List<Match> createMockRecentMatches() {
        return Arrays.asList(
            Match.builder()
                .id("3")
                .team1("South Africa")
                .team2("New Zealand")
                .team1Flag("🇿🇦")
                .team2Flag("🇳🇿")
                .status("Completed")
                .venue("Cape Town")
                .matchType("T20I")
                .team1Score(Score.builder()
                    .runs(178)
                    .wickets(6)
                    .overs(20.0)
                    .build())
                .team2Score(Score.builder()
                    .runs(182)
                    .wickets(4)
                    .overs(19.3)
                    .build())
                .result("New Zealand won by 6 wickets")
                .isLive(false)
                .build(),
                
            Match.builder()
                .id("4")
                .team1("Sri Lanka")
                .team2("Bangladesh")
                .team1Flag("🇱🇰")
                .team2Flag("🇧🇩")
                .status("Completed")
                .venue("Colombo")
                .matchType("ODI")
                .team1Score(Score.builder()
                    .runs(275)
                    .wickets(7)
                    .overs(50.0)
                    .build())
                .team2Score(Score.builder()
                    .runs(223)
                    .wickets(10)
                    .overs(45.2)
                    .build())
                .result("Sri Lanka won by 52 runs")
                .isLive(false)
                .build()
        );
    }

    private List<Match> createMockUpcomingMatches() {
        return Arrays.asList(
            Match.builder()
                .id("5")
                .team1("West Indies")
                .team2("Ireland")
                .team1Flag("🇼🇸")
                .team2Flag("🇮🇪")
                .status("Upcoming")
                .venue("Bridgetown, Barbados")
                .matchType("T20I")
                .liveText("Match starts at 7:30 PM IST")
                .isLive(false)
                .build(),
                
            Match.builder()
                .id("6")
                .team1("Afghanistan")
                .team2("Zimbabwe")
                .team1Flag("🇦🇫")
                .team2Flag("🇿🇼")
                .status("Upcoming")
                .venue("Sharjah Cricket Stadium")
                .matchType("ODI")
                .liveText("Match starts at 3:30 PM IST")
                .isLive(false)
                .build()
        );
    }
}
