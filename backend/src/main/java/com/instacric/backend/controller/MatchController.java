package com.instacric.backend.controller;

import com.instacric.backend.model.Match;
import com.instacric.backend.service.CricketService;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.http.MediaType;
import org.springframework.web.bind.annotation.*;
import reactor.core.publisher.Flux;
import reactor.core.publisher.Mono;

@RestController
@RequestMapping("/matches")
@RequiredArgsConstructor
@Slf4j
@CrossOrigin(origins = "*", maxAge = 3600)
public class MatchController {

    private final CricketService cricketService;

    @GetMapping("/live")
    public Flux<Match> getLiveMatches() {
        log.info("Fetching live matches");
        return cricketService.getLiveMatches()
            .doOnNext(match -> log.debug("Live match: {}", match.getId()))
            .doOnComplete(() -> log.info("Live matches fetch completed"));
    }

    @GetMapping("/recent")
    public Flux<Match> getRecentMatches() {
        log.info("Fetching recent matches");
        return cricketService.getRecentMatches()
            .doOnNext(match -> log.debug("Recent match: {}", match.getId()))
            .doOnComplete(() -> log.info("Recent matches fetch completed"));
    }

    @GetMapping("/upcoming")
    public Flux<Match> getUpcomingMatches() {
        log.info("Fetching upcoming matches");
        return cricketService.getUpcomingMatches()
            .doOnNext(match -> log.debug("Upcoming match: {}", match.getId()))
            .doOnComplete(() -> log.info("Upcoming matches fetch completed"));
    }

    @GetMapping("/{matchId}")
    public Mono<Match> getMatchById(@PathVariable String matchId) {
        log.info("Fetching match details for ID: {}", matchId);
        return cricketService.getMatchById(matchId)
            .doOnNext(match -> log.debug("Match details: {}", match.getId()))
            .doOnSuccess(match -> {
                if (match != null) {
                    log.info("Match details fetch completed for ID: {}", matchId);
                } else {
                    log.warn("Match not found for ID: {}", matchId);
                }
            });
    }

    @GetMapping(value = "/live/stream", produces = MediaType.TEXT_EVENT_STREAM_VALUE)
    public Flux<Match> getLiveMatchesStream() {
        log.info("Starting live matches stream");
        return cricketService.getLiveMatches()
            .repeat()
            .delayElements(java.time.Duration.ofSeconds(5))
            .doOnNext(match -> log.debug("Streaming live match: {}", match.getId()));
    }
}
