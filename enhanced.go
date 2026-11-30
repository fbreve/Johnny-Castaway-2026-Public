package main

import (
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

    col.rgb = clamp(col.rgb * (1.0 + strength) * lightingTint, 0.0, 1.0);
    finalColor = col * fragColor;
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

// Deliberately mild ambient colors preserve the 16-color artwork's character.
// Original day/night flags take precedence over wall-clock hours.
func enhancedLightingTint(hour float64, night bool) [3]float32 {
    if night {
        return [3]float32{0.975, 0.99, 1.025}
    }
    sunset := (hour - 14) / 4
    if sunset < 0 {
        sunset = 0
    }
    if sunset > 1 {
        sunset = 1
    }
    morning := (10 - hour) / 4
    if morning < 0 {
        morning = 0
    }
    if morning > 1 {
        morning = 1
    }
    return [3]float32{
        float32(1.0 + 0.04*sunset + 0.008*morning),
        float32(1.0 + 0.01*sunset),
        float32(1.0 - 0.025*sunset + 0.008*morning),
    }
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
    if activeConfig.DynamicLighting {
        now := time.Now()
        hour := float64(now.Hour()) + float64(now.Minute())/60
        tint = enhancedLightingTint(hour, night)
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
    src := rl.NewRectangle(0, 0, float32(virtualWidth), -float32(virtualHeight))
    dst := rl.NewRectangle(0, 0, float32(virtualWidth), float32(virtualHeight))
    rl.DrawTexturePro(source.Texture, src, dst, rl.Vector2Zero(), 0, rl.White)
    rl.EndShaderMode()
    rl.EndTextureMode()
    return enhancedSurface
}
