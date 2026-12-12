import { roomBeamColors } from "lib/gpu/room-colors";
import type { BeamShaderParams } from "lib/og/seed";

type Rgb = readonly [number, number, number];

const saturate = (x: number) => Math.min(1, Math.max(0, x));

function smoothstep(e0: number, e1: number, x: number) {
  const t = saturate((x - e0) / (e1 - e0));
  return t * t * (3 - 2 * t);
}

function mix(a: Rgb, b: Rgb, t: number): [number, number, number] {
  return [a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t, a[2] + (b[2] - a[2]) * t];
}

/**
 * CPU port of `shaders/room-beam.wgsl`, frozen at time 0, for browsers
 * without WebGPU. The beam is soft, so a small canvas scaled up by CSS
 * looks the same as the full-resolution shader. Keep in step with the WGSL.
 */
export function paintRoomBeamStill(
  canvas: HTMLCanvasElement,
  params: BeamShaderParams,
  width = 240,
) {
  const rect = canvas.getBoundingClientRect();
  const aspect = rect.width > 0 && rect.height > 0 ? rect.height / rect.width : 9 / 16;
  const w = width;
  const h = Math.max(1, Math.round(width * aspect));
  canvas.width = w;
  canvas.height = h;

  const ctx = canvas.getContext("2d");
  if (!ctx) return;
  const image = ctx.createImageData(w, h);
  const { room, shade, mid, flare_dry, flare_wet, flare_hot } = roomBeamColors;
  const { origin, ang0, intensity, mode } = params;

  // time = 0: breathe and the sin(time) terms vanish; sway and drift don't.
  const sway = 0.01 * Math.sin(ang0);
  const phase = ang0 * 0.35;
  const driftX = 0.78 + 0.1 * Math.sin(phase) + 0.022 * Math.sin(phase * 1.3);
  const driftY = 0.2 + 0.065 * Math.sin(phase + 0.85) + 0.018 * Math.sin(1.1);
  let cx = origin[0] + (driftX - 0.5) * 0.14 + sway;
  let cy = origin[1] + (driftY - 0.35) * 0.14;
  if (mode > 1.5) {
    cy = cy + (0.42 - cy) * 0.55;
  } else if (mode > 0.5) {
    cx = cx + (0.5 - cx) * 0.35;
    cy = cy + (1.08 - cy) * 0.35;
  }

  const distScale = mode > 0.5 ? 0.72 : 0.95;
  const wedgeW = mode > 0.5 ? 0.7 : 0.4;

  for (let j = 0; j < h; j++) {
    for (let i = 0; i < w; i++) {
      const px = (i + 0.5) / w;
      const py = 1 - (j + 0.5) / h;

      const lightSide = smoothstep(0.02, 0.22, (px - 0.28) * 0.85 + (py - 0.15) * 1.15);
      const tx = px - cx;
      const ty = py - cy;
      const dist = Math.hypot(tx * 0.85, ty * 1.05);
      const nearWindow = saturate(1 - dist * distScale);
      const ang = Math.atan2(-ty, -tx);
      const wedge = smoothstep(wedgeW, 0.12, Math.abs(ang - ang0));
      let beam = nearWindow * (0.3 + 0.7 * wedge) * intensity;
      if (mode < 0.5) beam *= lightSide;

      let color = mix(room, shade, smoothstep(0, 0.7, py));
      color = mix(color, [mid[0] * 0.55, mid[1] * 0.55, mid[2] * 0.55], (1 - px) * 0.12 * (1 - beam));

      if (mode > 1.5) {
        const glow = saturate(1 - Math.hypot((px - cx) * 1.6, (py - 0.12) * 3.2));
        color = mix(color, flare_dry, glow * 0.22 * intensity);
      }

      const hot = Math.pow(nearWindow * wedge, 2.2) * (mode > 0.5 ? 1 : lightSide);
      color = mix(color, flare_dry, saturate(beam * 0.9) * 0.75);
      color = mix(color, flare_wet, saturate(beam * beam * 1.1) * 0.9);
      color = mix(color, flare_hot, saturate(hot) * 0.95);

      const well = smoothstep(0.55, 0.15, Math.hypot((px - 0.22) * 1.4, (py - 0.28) * 1.1));
      color = mix(color, room, well * 0.35);

      const k = (j * w + i) * 4;
      image.data[k] = color[0] * 255;
      image.data[k + 1] = color[1] * 255;
      image.data[k + 2] = color[2] * 255;
      image.data[k + 3] = 255;
    }
  }
  ctx.putImageData(image, 0, 0);
}
