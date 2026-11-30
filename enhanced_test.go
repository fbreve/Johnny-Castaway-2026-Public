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
    if noon == [3]float32{1, 1, 1} {
        t.Fatalf("lighting must be visible even at noon: %v", noon)
    }
    if noon[0] <= 1 || noon[2] >= 1 {
        t.Fatalf("daytime should have a mild warm tint: %v", noon)
    }
    evening := enhancedLightingTint(17.5, false)
    if evening[0] <= noon[0] || evening[2] >= noon[2] {
        t.Fatalf("late afternoon must be warmer than noon: %v vs %v", evening, noon)
    }
    night := enhancedLightingTint(23, true)
    if night[2] <= night[0] || night[0] >= 1 {
        t.Fatalf("night must be noticeably cooler and dimmer: %v", night)
    }
}

func TestEnhancedLightingPositionAndGlow(t *testing.T) {
    morning := enhancedLightingCenter(7, false)
    midday := enhancedLightingCenter(12, false)
    evening := enhancedLightingCenter(17, false)
    if !(morning[0] < midday[0] && midday[0] < evening[0]) {
        t.Fatalf("daytime light must travel horizontally: %v %v %v", morning, midday, evening)
    }
    if midday[1] <= morning[1] || midday[1] <= evening[1] {
        t.Fatalf("sun should be highest at midday: %v %v %v", morning, midday, evening)
    }
    if night := enhancedLightingCenter(22, true); night[1] < 0.75 {
        t.Fatalf("night light should remain above the horizon: %v", night)
    }

    noonColor, noonStrength := enhancedLightAppearance(12, false)
    sunsetColor, sunsetStrength := enhancedLightAppearance(17, false)
    moonColor, moonStrength := enhancedLightAppearance(23, true)
    if noonStrength <= 0 || sunsetStrength <= noonStrength || moonStrength <= 0 {
        t.Fatalf("light sources must remain visible at all hours: %v %v %v", noonStrength, sunsetStrength, moonStrength)
    }
    if sunsetColor[2] >= noonColor[2] {
        t.Fatalf("sunset glow should be warmer than noon: %v vs %v", sunsetColor, noonColor)
    }
    if moonColor[2] <= moonColor[0] {
        t.Fatalf("night light should be blue: %v", moonColor)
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
