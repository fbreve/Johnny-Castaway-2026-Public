package main

import (
    "math"
    "time"

    rl "github.com/gen2brain/raylib-go/raylib"
)

// The shader is a separate 640x480 (or widescreen virtual resolution) pass:
// it must run BEFORE the user's existing scaling/CRT filter. No pixel positions
// or original animation timings are changed.
const enhancedOceanLightingFS = `#version 330
in vec2 fragTexCoord;
in vec4 fragColor;
uniform sampler2D texture0;
uniform sampler2D oceanReference;
uniform vec2 frameSize;
uniform float timeSeconds;
uniform float waterlineY;
uniform float oceanEnabled;
uniform vec3 lightingTint;
uniform float lightingEnabled;
uniform vec2 lightCenter;
uniform vec3 lightColor;
uniform float lightStrength;
out vec4 finalColor;

void main() {
    vec4 col = texture(texture0, fragTexCoord);
    // Compare native texel centers, not filtered output, to avoid changing
    // foreground sprites and overlays that cover the pristine ocean.
    vec2 texelUV = (floor(fragTexCoord * frameSize) + vec2(0.5)) / frameSize;
    vec3 original = texture(texture0, texelUV).rgb;
    vec3 sea = texture(oceanReference, texelUV).rgb;
    float sameAsSea = 1.0 - step(0.025, length(original - sea));

    // gl_FragCoord has a bottom-left origin inside the render target.
    float sceneY = frameSize.y - gl_FragCoord.y;
    float insideWater = step(waterlineY, sceneY);

    vec2 xy = gl_FragCoord.xy;
    float ripple = sin(xy.y * 0.16 + xy.x * 0.038 + timeSeconds * 1.35);
    float glint = max(0.0, sin(xy.y * 0.35 - timeSeconds * 1.8
                     + 1.5 * sin(xy.x * 0.075 + timeSeconds * 0.4)));
    glint = glint * glint * glint * glint;
    float strength = (0.018 * ripple + 0.06 * glint) *
                     oceanEnabled * sameAsSea * insideWater;

    col.rgb *= 1.0 + strength;

    if (lightingEnabled > 0.5) {
        // Broad, stationary screen-space illumination: unlike a wave UV
        // displacement, this must not shift characters or animation pixels.
        // The center follows local time slowly and is high in the sky.
        vec2 uv = gl_FragCoord.xy / frameSize;
        vec2 delta = uv - lightCenter;
        delta.x *= frameSize.x / frameSize.y;
        float halo = exp(-dot(delta, delta) * 13.0);
        float atmosphere = exp(-dot(delta, delta) * 3.0);
        float sky = smoothstep(0.57, 0.83, uv.y);
        float luminance = dot(col.rgb, vec3(0.2126, 0.7152, 0.0722));

        // Subtle local brightness changes continuously without changing the
        // script frame rate, while the broad ambient tint is time-dependent.
        float breathe = 1.0 + 0.018 * sin(timeSeconds * 0.4);
        float glow = lightStrength * (0.72 * halo + 0.28 * atmosphere) * breathe;
        col.rgb = col.rgb * lightingTint
                + lightColor * glow * (0.40 + 0.60 * luminance)
                + lightColor * (0.018 * sky);
    }

    finalColor = vec4(clamp(col.rgb, 0.0, 1.0), col.a) * fragColor;
}`

var (
    enhancedShader rl.Shader
    enhancedSurface *rl.RenderTexture2D
    oceanReference *rl.RenderTexture2D
    enhancedReferenceLoc int32
    enhancedFrameSizeLoc int32
    enhancedTimeLoc int32
    enhancedWaterlineLoc int32
    enhancedOceanEnabledLoc int32
    enhancedLightingLoc int32
    enhancedLightingEnabledLoc int32
    enhancedLightCenterLoc int32
    enhancedLightColorLoc int32
    enhancedLightStrengthLoc int32
)

func enhancedInit() {
    if !activeConfig.OceanShimmer && !activeConfig.DynamicLighting {
        return
    }
    enhancedShader = rl.LoadShaderFromMemory("", enhancedOceanLightingFS)
    if enhancedShader.ID == 0 {
        return
    }
    rt := rl.LoadRenderTexture(int32(virtualWidth), int32(virtualHeight))
    enhancedSurface = &rt
    enhancedReferenceLoc = rl.GetShaderLocation(enhancedShader, "oceanReference")
    enhancedFrameSizeLoc = rl.GetShaderLocation(enhancedShader, "frameSize")
    enhancedTimeLoc = rl.GetShaderLocation(enhancedShader, "timeSeconds")
    enhancedWaterlineLoc = rl.GetShaderLocation(enhancedShader, "waterlineY")
    enhancedOceanEnabledLoc = rl.GetShaderLocation(enhancedShader, "oceanEnabled")
    enhancedLightingLoc = rl.GetShaderLocation(enhancedShader, "lightingTint")
    enhancedLightingEnabledLoc = rl.GetShaderLocation(enhancedShader, "lightingEnabled")
    enhancedLightCenterLoc = rl.GetShaderLocation(enhancedShader, "lightCenter")
    enhancedLightColorLoc = rl.GetShaderLocation(enhancedShader, "lightColor")
    enhancedLightStrengthLoc = rl.GetShaderLocation(enhancedShader, "lightStrength")
}

func grReleaseOceanReference() {
    if oceanReference != nil {
        rl.UnloadRenderTexture(*oceanReference)
        oceanReference = nil
    }
}

// Capture the raw sea background only for island scenes, before their sprites
// are drawn. The existing background remains the authoritative scene buffer.
func grCaptureOceanReference() {
    grReleaseOceanReference()
    if enhancedSurface == nil || grBackgroundSur == nil {
        return
    }
    rt := rl.LoadRenderTexture(int32(virtualWidth), int32(virtualHeight))
    oceanReference = &rt
    rl.BeginTextureMode(rt)
    rl.ClearBackground(rl.Blank)
    src := rl.NewRectangle(0, 0, float32(virtualWidth), -float32(virtualHeight))
    dst := rl.NewRectangle(0, 0, float32(virtualWidth), float32(virtualHeight))
    rl.DrawTexturePro(grBackgroundSur.Texture, src, dst, rl.Vector2Zero(), 0, rl.White)
    rl.EndTextureMode()
}

func enhancedClose() {
    grReleaseOceanReference()
    if enhancedSurface != nil {
        rl.UnloadRenderTexture(*enhancedSurface)
        enhancedSurface = nil
    }
    if enhancedShader.ID != 0 {
        rl.UnloadShader(enhancedShader)
        enhancedShader = rl.Shader{}
    }
}

// The horizon is approximately 170px in the day backgrounds, 220px at night.
// The extra pristine-ocean comparison prevents brightening the island or sprites.
func enhancedWaterline(night bool) float32 {
    if night {
        return 220
    }
    return 170
}

// The first prototype returned exactly neutral RGB at noon, making the
// "Dynamic Lighting" option invisible for most daytime tests. Always provide
// a visible-but-conservative ambient grade, plus a localized light source.
func enhancedLightingTint(hour float64, night bool) [3]float32 {
    if night {
        return [3]float32{0.91, 0.955, 1.045}
    }
    // Daytime lighting is warmer toward sunrise/sunset and neutral-warm
    // around noon. The center halo is independent of this global grade.
    morning := clampEnhanced((10-hour)/4, 0, 1)
    evening := clampEnhanced((hour-14)/4, 0, 1)
    warmth := morning
    if evening > warmth {
        warmth = evening
    }
    return [3]float32{
        float32(1.035 + 0.08*warmth),
        float32(1.018 + 0.004*warmth),
        float32(0.99 - 0.085*warmth),
    }
}

func clampEnhanced(v, low, high float64) float64 {
    if v < low {
        return low
    }
    if v > high {
        return high
    }
    return v
}

// Native shader coordinates have their origin at the lower-left. Keep the
// light above the ocean horizon even in 16:9/ultrawide compositions.
func enhancedLightingCenter(hour float64, night bool) [2]float32 {
    if night {
        return [2]float32{0.77, 0.83}
    }
    progress := clampEnhanced((hour-6)/12, 0, 1)
    height := 0.77 + 0.15*(1.0-math.Abs(2.0*progress-1.0))
    return [2]float32{float32(0.18 + 0.64*progress), float32(height)}
}

func enhancedLightAppearance(hour float64, night bool) ([3]float32, float32) {
    if night {
        return [3]float32{0.33, 0.55, 1.0}, 0.19
    }
    // Warm orange at the edges of the day, pale golden overhead at noon.
    progress := clampEnhanced((hour-6)/12, 0, 1)
    warmth := math.Abs(2.0*progress-1.0)
    return [3]float32{1.0, float32(0.98 - 0.30*warmth), float32(0.83 - 0.44*warmth)},
        float32(0.15 + 0.08*warmth)
}

func grApplyEnhancedEffects(source *rl.RenderTexture2D) *rl.RenderTexture2D {
    if source == nil || enhancedSurface == nil || oceanReference == nil || enhancedShader.ID == 0 {
        return source
    }
    night := islandState.night != 0
    line := []float32{enhancedWaterline(night)}
    oceanOn := []float32{0}
    if activeConfig.OceanShimmer {
        oceanOn[0] = 1
    }
    tint := [3]float32{1, 1, 1}
    center := [2]float32{0.5, 0.85}
    lightColor := [3]float32{1, 1, 1}
    lightStrength := float32(0)
    lightingOn := []float32{0}
    if activeConfig.DynamicLighting {
        now := time.Now()
        hour := float64(now.Hour()) + float64(now.Minute())/60
        tint = enhancedLightingTint(hour, night)
        center = enhancedLightingCenter(hour, night)
        lightColor, lightStrength = enhancedLightAppearance(hour, night)
        lightingOn[0] = 1
    }
    size := []float32{float32(virtualWidth), float32(virtualHeight)}
    seconds := []float32{float32(rl.GetTime())}

    rl.BeginTextureMode(*enhancedSurface)
    rl.ClearBackground(rl.Blank)
    rl.BeginShaderMode(enhancedShader)
    rl.SetShaderValueTexture(enhancedShader, enhancedReferenceLoc, oceanReference.Texture)
    rl.SetShaderValue(enhancedShader, enhancedFrameSizeLoc, size, rl.ShaderUniformVec2)
    rl.SetShaderValue(enhancedShader, enhancedTimeLoc, seconds, rl.ShaderUniformFloat)
    rl.SetShaderValue(enhancedShader, enhancedWaterlineLoc, line, rl.ShaderUniformFloat)
    rl.SetShaderValue(enhancedShader, enhancedOceanEnabledLoc, oceanOn, rl.ShaderUniformFloat)
    rl.SetShaderValue(enhancedShader, enhancedLightingLoc, tint[:], rl.ShaderUniformVec3)
    rl.SetShaderValue(enhancedShader, enhancedLightingEnabledLoc, lightingOn, rl.ShaderUniformFloat)
    rl.SetShaderValue(enhancedShader, enhancedLightCenterLoc, center[:], rl.ShaderUniformVec2)
    rl.SetShaderValue(enhancedShader, enhancedLightColorLoc, lightColor[:], rl.ShaderUniformVec3)
    rl.SetShaderValue(enhancedShader, enhancedLightStrengthLoc, []float32{lightStrength}, rl.ShaderUniformFloat)
    src := rl.NewRectangle(0, 0, float32(virtualWidth), -float32(virtualHeight))
    dst := rl.NewRectangle(0, 0, float32(virtualWidth), float32(virtualHeight))
    rl.DrawTexturePro(source.Texture, src, dst, rl.Vector2Zero(), 0, rl.White)
    rl.EndShaderMode()
    rl.EndTextureMode()
    return enhancedSurface
}
