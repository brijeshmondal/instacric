package com.instacric.backend.model;

import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Data;
import lombok.NoArgsConstructor;

@Data
@Builder
@NoArgsConstructor
@AllArgsConstructor
public class Match {
    private String id;
    private String team1;
    private String team2;
    private String team1Flag;
    private String team2Flag;
    private String status;
    private String venue;
    private String matchType;
    private String result;
    private Score team1Score;
    private Score team2Score;
    private String liveText;
    private boolean isLive;
}
