package com.instacric.backend.model;

import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Data;
import lombok.NoArgsConstructor;

@Data
@Builder
@NoArgsConstructor
@AllArgsConstructor
public class Score {
    private int runs;
    private int wickets;
    private double overs;
    private Integer target;
    private String runRate;
    
    public String getScoreText() {
        return String.format("%d/%d (%.1f ov)", runs, wickets, overs);
    }
}
