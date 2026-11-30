package main

import (
    "strings"
    "testing"
)

func TestEnhancedWaterline(t *testing.T) {
    if enhancedWaterline(false) != 170 || enhancedWaterline(true) != 220 {
        t.Fatal("day and night must use distinct conservative ocean horizons")
    }
}

func TestEnhancedLightingTint(t *testing.T) {
    noon := enhancedLightingTint(12, false)
    if noon != [3]float32{1, 1, 1} {
        t.Fatalf("midday should preserve the source palette: %v", noon)
    }
    evening := enhancedLightingTint(17.5, false)
    if evening[0] <= 1 || evening[2] >= 1 {
        t.Fatalf("late afternoon should become subtly warmer: %v", evening)
    }
    night := enhancedLightingTint(23, true)
    if night[2] <= night[0] {
        t.Fatalf("night must be slightly cooler: %v", night)
    }
}

func TestEnhancedEffectsOffByDefaultInConfigFormat(t *testing.T) {
    cfg := &TConfig{}
    contents := formatConfig(cfg)
    for _, line := range []string{"oceanShimmer=false", "dynamicLighting=false"} {
        if !strings.Contains(contents, line+"\n") {
            t.Errorf("missing default-off setting %s", line)
        }
    }
    cfg.OceanShimmer = true
    cfg.DynamicLighting = true
    contents = formatConfig(cfg)
    for _, line := range []string{"oceanShimmer=true", "dynamicLighting=true"} {
        if !strings.Contains(contents, line+"\n") {
            t.Errorf("missing enabled setting %s", line)
        }
    }
}
