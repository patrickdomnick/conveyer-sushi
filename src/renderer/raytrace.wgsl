// Conveyor Sushi v1.0 — Multi-Theme Real-Time WebGPU WGSL Analytical Raytracer
// 4 Worlds (Wood+Sushi, Water+Fish, Roads+Cars, Factory+Packages)
// 4 Special Mechanics (Limitless ∞, Roadblocks, Directional Ports, Passthrough Overpasses)
// Linear-Space PBR: sRGB -> toLinear() -> Lighting -> ACES -> sqrt

struct RenderUniforms {
  resolution : vec2<f32>,
  time       : f32,
  pad0       : f32,
};

struct NodeItem {
  pos  : vec4<f32>, // wx, liftY, wz, radius
  info : vec4<f32>, // capCount, connected, flags, timer
};

struct EdgeItem {
  geom : vec4<f32>, // x0, z0, x1, z1
  info : vec4<f32>, // count (0/1/2), animProgress, flashTimer, eflags
};

struct PropItem {
  pos  : vec4<f32>, // wx, wy, wz, cellSize
  info : vec4<f32>, // kind (1=roadblock, 2=passthrough), pflags, timer, seed
};

struct TravelerItem {
  pos  : vec4<f32>, // wx, wy, wz, yawAngle
  info : vec4<f32>, // variant (0..3), scale, glow, travelPhase
};

// Exact 1920-float ABI parity with sim/engine.go and src/main.ts (SCENE_BUFFER_BYTES = 1920 * 4)
struct SceneData {
  h0        : vec4<f32>, // elapsedSec, gridCols, gridRows, cellSize
  h1        : vec4<f32>, // boardCenterX, boardCenterZ, nodeCount, edgeCount
  h2        : vec4<f32>, // selectedNodeIdx, phase, themeIdx, victoryT
  h3        : vec4<f32>, // sunDirX, sunDirY, sunDirZ, victoryWaveRadius
  h4        : vec4<f32>, // dragActive, dragFromX, dragFromZ, dragToX
  h5        : vec4<f32>, // dragToZ, dragValid, dragTargetIdx, connectedRatio
  h6        : vec4<f32>, // alertKind, alertTimer, propCount, travelerActiveCount
  h7        : vec4<f32>, // boardHalfW, boardHalfH, hoveredNodeIdx, hoveredEdgeIdx
  pal       : array<vec4<f32>, 8>,
  nodes     : array<NodeItem, 64>,
  edges     : array<EdgeItem, 96>,
  props     : array<PropItem, 32>,
  travelers : array<TravelerItem, 40>,
};

@group(0) @binding(0) var<uniform> uRender : RenderUniforms;
@group(0) @binding(1) var<storage, read> scene : SceneData;

struct VsOut {
  @builtin(position) clipPos : vec4<f32>,
  @location(0) uv : vec2<f32>,
};

@vertex
fn vs_main(@builtin(vertex_index) vid : u32) -> VsOut {
  var positions = array<vec2<f32>, 3>(
    vec2<f32>(-1.0, -1.0),
    vec2<f32>( 3.0, -1.0),
    vec2<f32>(-1.0,  3.0),
  );
  let p = positions[vid];
  var out : VsOut;
  out.clipPos = vec4<f32>(p, 0.0, 1.0);
  out.uv = p * 0.5 + vec2<f32>(0.5, 0.5);
  return out;
}

const PI : f32 = 3.14159265;
const TWO_PI : f32 = 6.28318530;

fn toLinear(c : vec3<f32>) -> vec3<f32> {
  return c * c;
}

fn acesToneMap(x : vec3<f32>) -> vec3<f32> {
  let a = 2.51;
  let b = 0.03;
  let c = 2.43;
  let d = 0.59;
  let e = 0.14;
  return clamp((x * (a * x + b)) / (x * (c * x + d) + e), vec3<f32>(0.0), vec3<f32>(1.0));
}

fn hash21(p : vec2<f32>) -> f32 {
  let h = dot(p, vec2<f32>(127.1, 311.7));
  return fract(sin(h) * 43758.5453);
}

fn valueNoise(p : vec2<f32>) -> f32 {
  let i = floor(p);
  let f = fract(p);
  let u = f * f * (3.0 - 2.0 * f);
  let a = hash21(i + vec2<f32>(0.0, 0.0));
  let b = hash21(i + vec2<f32>(1.0, 0.0));
  let c = hash21(i + vec2<f32>(0.0, 1.0));
  let d = hash21(i + vec2<f32>(1.0, 1.0));
  return mix(mix(a, b, u.x), mix(c, d, u.x), u.y);
}

// ---------------------------------------------------------------------------
// 2D Distance Helpers for Crisp Numerals (1..8), Checkmark (0) & Infinity (∞)
// ---------------------------------------------------------------------------
fn sdSegment(p : vec2<f32>, a : vec2<f32>, b : vec2<f32>) -> f32 {
  let pa = p - a;
  let ba = b - a;
  let h = clamp(dot(pa, ba) / max(dot(ba, ba), 1e-5), 0.0, 1.0);
  return length(pa - ba * h);
}

fn sdBox2(p : vec2<f32>, b : vec2<f32>) -> f32 {
  let d = abs(p) - b;
  return length(max(d, vec2<f32>(0.0))) + min(max(d.x, d.y), 0.0);
}

fn sdInfinity(p : vec2<f32>) -> f32 {
  let cL = abs(length(p - vec2<f32>(-0.22, 0.0)) - 0.21);
  let cR = abs(length(p - vec2<f32>( 0.22, 0.0)) - 0.21);
  return min(cL, cR);
}

fn sdDigit(p : vec2<f32>, digit : i32) -> f32 {
  let w : f32 = 0.24;
  let h : f32 = 0.36;
  let tl = vec2<f32>(-w,  h);
  let tr = vec2<f32>( w,  h);
  let ml = vec2<f32>(-w,  0.0);
  let mr = vec2<f32>( w,  0.0);
  let bl = vec2<f32>(-w, -h);
  let br = vec2<f32>( w, -h);

  if (digit <= 0) {
    let d1 = sdSegment(p, vec2<f32>(-0.26, -0.02), vec2<f32>(-0.05, -0.24));
    let d2 = sdSegment(p, vec2<f32>(-0.05, -0.24), vec2<f32>( 0.30,  0.24));
    return min(d1, d2);
  }
  if (digit == 1) {
    let stem = sdSegment(p, vec2<f32>(0.03, -h), vec2<f32>(0.03, h));
    let serif = sdSegment(p, vec2<f32>(-0.14, 0.22), vec2<f32>(0.03, h));
    let base = sdSegment(p, vec2<f32>(-0.16, -h), vec2<f32>(0.20, -h));
    return min(stem, min(serif, base));
  }
  if (digit == 2) {
    return min(min(sdSegment(p, tl, tr), sdSegment(p, tr, mr)), min(sdSegment(p, mr, ml), min(sdSegment(p, ml, bl), sdSegment(p, bl, br))));
  }
  if (digit == 3) {
    return min(min(sdSegment(p, tl, tr), sdSegment(p, tr, br)), min(sdSegment(p, vec2<f32>(-0.16, 0.0), mr), sdSegment(p, bl, br)));
  }
  if (digit == 4) {
    return min(sdSegment(p, tl, ml), min(sdSegment(p, ml, mr), sdSegment(p, tr, br)));
  }
  if (digit == 5) {
    return min(min(sdSegment(p, tr, tl), sdSegment(p, tl, ml)), min(sdSegment(p, ml, mr), min(sdSegment(p, mr, br), sdSegment(p, br, bl))));
  }
  if (digit == 6) {
    return min(min(sdSegment(p, tr, tl), sdSegment(p, tl, bl)), min(sdSegment(p, bl, br), min(sdSegment(p, br, mr), sdSegment(p, mr, ml))));
  }
  if (digit == 7) {
    return min(sdSegment(p, tl, tr), sdSegment(p, tr, vec2<f32>(-0.04, -h)));
  }
  return min(min(sdSegment(p, tl, tr), sdSegment(p, tr, br)), min(min(sdSegment(p, br, bl), sdSegment(p, bl, tl)), sdSegment(p, ml, mr)));
}

// ---------------------------------------------------------------------------
// Analytical Ray-Primitive Intersections
// ---------------------------------------------------------------------------
fn intersectAABB(ro : vec3<f32>, invRd : vec3<f32>, bmin : vec3<f32>, bmax : vec3<f32>) -> vec2<f32> {
  let t0 = (bmin - ro) * invRd;
  let t1 = (bmax - ro) * invRd;
  let tmin = min(t0, t1);
  let tmax = max(t0, t1);
  return vec2<f32>(max(max(tmin.x, tmin.y), tmin.z), min(min(tmax.x, tmax.y), tmax.z));
}

fn boxNormal(hitP : vec3<f32>, bmin : vec3<f32>, bmax : vec3<f32>) -> vec3<f32> {
  let c = (bmin + bmax) * 0.5;
  let h = (bmax - bmin) * 0.5;
  let p = (hitP - c) / max(h, vec3<f32>(1e-4));
  let ap = abs(p);
  if (ap.y >= ap.x && ap.y >= ap.z) {
    return vec3<f32>(0.0, select(-1.0, 1.0, p.y >= 0.0), 0.0);
  }
  if (ap.x >= ap.z) {
    return vec3<f32>(select(-1.0, 1.0, p.x >= 0.0), 0.0, 0.0);
  }
  return vec3<f32>(0.0, 0.0, select(-1.0, 1.0, p.z >= 0.0));
}

fn intersectCylinderY(ro : vec3<f32>, rd : vec3<f32>, cx : f32, cz : f32, y0 : f32, y1 : f32, r : f32) -> vec2<f32> {
  var bestT : f32 = 1e9;
  var isTop : f32 = 0.0;

  if (abs(rd.y) > 1e-5) {
    let tCap = (y1 - ro.y) / rd.y;
    if (tCap > 0.0 && tCap < bestT) {
      let px = ro.x + rd.x * tCap - cx;
      let pz = ro.z + rd.z * tCap - cz;
      if (px * px + pz * pz <= r * r) {
        bestT = tCap;
        isTop = 1.0;
      }
    }
  }

  let ox = ro.x - cx;
  let oz = ro.z - cz;
  let a = rd.x * rd.x + rd.z * rd.z;
  let b = 2.0 * (ox * rd.x + oz * rd.z);
  let c = ox * ox + oz * oz - r * r;
  let disc = b * b - 4.0 * a * c;
  if (disc >= 0.0 && a > 1e-6) {
    let tSide = (-b - sqrt(disc)) / (2.0 * a);
    if (tSide > 0.0 && tSide < bestT) {
      let hy = ro.y + rd.y * tSide;
      if (hy >= y0 && hy <= y1) {
        bestT = tSide;
        isTop = 0.0;
      }
    }
  }

  return vec2<f32>(bestT, isTop);
}

fn computeTableShadow(p : vec3<f32>, sunDir : vec3<f32>, halfW : f32, halfH : f32, boardOffZ : f32) -> f32 {
  if (abs(p.x) > halfW + 0.28 || abs(p.z - boardOffZ) > halfH + 0.28) {
    return 1.0;
  }
  var sh : f32 = 1.0;
  let nCount = i32(scene.h1.z);
  let shiftXZ = sunDir.xz / max(sunDir.y, 0.25) * 0.09;
  let sp = p.xz + shiftXZ;

  for (var i : i32 = 0; i < nCount; i = i + 1) {
    let nd = scene.nodes[i];
    let r = nd.pos.w;
    if (abs(sp.x - nd.pos.x) > r + 0.14 || abs(sp.y - nd.pos.z) > r + 0.14) {
      continue;
    }
    let d = length(sp - nd.pos.xz) - r;
    if (d < 0.09) {
      sh = min(sh, mix(0.42, 1.0, smoothstep(-0.02, 0.085, d)));
    }
    let dAO = length(p.xz - nd.pos.xz) - r;
    if (dAO < 0.05) {
      sh = min(sh, mix(0.55, 1.0, smoothstep(-0.01, 0.05, dAO)));
    }
  }

  let pCount = i32(scene.h6.z);
  for (var i : i32 = 0; i < pCount; i = i + 1) {
    let pr = scene.props[i];
    let halfS = pr.pos.w * 0.36;
    if (abs(sp.x - pr.pos.x) > halfS + 0.12 || abs(sp.y - pr.pos.z) > halfS + 0.12) {
      continue;
    }
    let d = sdBox2(sp - pr.pos.xz, vec2<f32>(halfS));
    if (d < 0.08) {
      sh = min(sh, mix(0.48, 1.0, smoothstep(-0.02, 0.08, d)));
    }
  }

  let eCount = i32(scene.h1.w);
  let cellSize = scene.h0.w;
  let beltHalfW = cellSize * 0.14;
  for (var i : i32 = 0; i < eCount; i = i + 1) {
    let ed = scene.edges[i];
    let cnt = i32(ed.info.x + 0.5);
    if (cnt <= 0) {
      continue;
    }
    let dSeg = sdSegment(p.xz + shiftXZ * 0.4, ed.geom.xy, ed.geom.zw);
    let w = select(beltHalfW * 0.85, beltHalfW * 1.65, cnt == 2);
    if (dSeg < w + 0.04) {
      sh = min(sh, mix(0.64, 1.0, smoothstep(w * 0.6, w + 0.04, dSeg)));
    }
  }
  return sh;
}

// ---------------------------------------------------------------------------
// Main Fragment Raytracer
// ---------------------------------------------------------------------------
@fragment
fn fs_main(in : VsOut) -> @location(0) vec4<f32> {
  let aspect = uRender.resolution.x / max(uRender.resolution.y, 1.0);
  let ndc = in.uv * 2.0 - vec2<f32>(1.0, 1.0);

  // Aspect-aware camera matching src/camera.ts exactly!
  let tLand = clamp((aspect - 0.62) / 0.72, 0.0, 1.0);
  let camPos = vec3<f32>(0.0, mix(12.8, 7.35, tLand), mix(2.15, 1.32, tLand));
  let camTarget = vec3<f32>(0.0, 0.0, 0.06);
  let forward = normalize(camTarget - camPos);
  let right = normalize(cross(forward, vec3<f32>(0.0, 1.0, 0.0)));
  let up = cross(right, forward);
  let tanHalfFov = tan(0.72 * 0.5);

  let rd = normalize(
    forward +
    right * (ndc.x * aspect * tanHalfFov) +
    up * (ndc.y * tanHalfFov)
  );
  let ro = camPos;
  let invRd = 1.0 / select(rd, vec3<f32>(1e-5), abs(rd) < vec3<f32>(1e-5));

  // Linearized theme palette
  let cDeck    = toLinear(scene.pal[0].rgb);
  let cFrame   = toLinear(scene.pal[1].rgb);
  let cPlate   = toLinear(scene.pal[2].rgb);
  let cActive  = toLinear(scene.pal[3].rgb);
  let cJade    = toLinear(scene.pal[4].rgb);
  let cTrack   = toLinear(scene.pal[5].rgb);
  let cGold    = toLinear(scene.pal[6].rgb);
  let cCrimson = toLinear(scene.pal[7].rgb);

  let elapsed   = scene.h0.x;
  let cellSize  = scene.h0.w;
  let boardOffZ = scene.h1.y;
  let nodeCount = i32(scene.h1.z);
  let edgeCount = i32(scene.h1.w);
  let phase     = i32(scene.h2.y + 0.5);
  let themeIdx  = i32(scene.h2.z + 0.5);
  let victoryT  = scene.h2.w;
  let sunDir    = normalize(scene.h3.xyz);
  let waveRad   = scene.h3.w;
  let propCount = i32(scene.h6.z);
  let travCount = i32(scene.h6.w);
  let halfW     = scene.h7.x;
  let halfH     = scene.h7.y;
  let hovEdge   = i32(scene.h7.w + select(-0.5, 0.5, scene.h7.w >= 0.0));

  var bestT : f32 = 1e9;
  var hitN = vec3<f32>(0.0, 1.0, 0.0);
  var hitAlbedo = cFrame;
  var hitRough : f32 = 0.55;
  var hitMetal : f32 = 0.0;
  var hitEmissive = vec3<f32>(0.0);
  var hitKind : i32 = 0; // 0=deck, 1=frame, 2=track, 3=station, 4=traveler, 5=prop

  // -------------------------------------------------------------------------
  // 1. Base Theme Surface Plane (y = 0.0)
  // -------------------------------------------------------------------------
  if (rd.y < -1e-4) {
    let tPlane = -ro.y / rd.y;
    if (tPlane > 0.0) {
      bestT = tPlane;
      let p = ro + rd * tPlane;
      let lp = vec2<f32>(p.x, p.z - boardOffZ);
      let dBoard = sdBox2(lp, vec2<f32>(halfW + 0.06, halfH + 0.06));
      let dFrame = sdBox2(lp, vec2<f32>(halfW + 0.19, halfH + 0.19));

      if (dBoard <= 0.0) {
        let cellEdgeX = abs(fract((lp.x + halfW) / cellSize + 0.5) - 0.5) * cellSize;
        let cellEdgeZ = abs(fract((lp.y + halfH) / cellSize + 0.5) - 0.5) * cellSize;
        let gridLine = smoothstep(0.004, 0.011, min(cellEdgeX, cellEdgeZ));
        let gx = abs(fract((lp.x + halfW) / cellSize) - 0.5) * cellSize;
        let gz = abs(fract((lp.y + halfH) / cellSize) - 0.5) * cellSize;
        let centerDot = smoothstep(0.016, 0.030, length(vec2<f32>(gx, gz)));

        if (themeIdx == 0) {
          // Theme 0: Oiled Hinoki Cypress Wood Counter
          let grain = valueNoise(vec2<f32>(lp.x * 2.2, lp.y * 16.0)) * 0.55 +
                      sin(lp.y * 42.0 + valueNoise(lp * 3.5) * 4.0) * 0.08;
          var col = cDeck * (0.88 + 0.20 * grain);
          col = mix(cFrame * 0.55, col, 0.72 + 0.28 * gridLine);
          col = mix(cDeck * 0.78, col, 0.55 + 0.45 * centerDot);
          hitAlbedo = col;
          hitRough = 0.40;
        } else if (themeIdx == 1) {
          // Theme 1: Sparkling Animated Turquoise Koi Lagoon with Caustics!
          let w1 = sin(lp.x * 7.5 + elapsed * 1.8 + sin(lp.y * 5.0 - elapsed * 1.1));
          let w2 = cos(lp.y * 8.5 - elapsed * 1.5 + cos(lp.x * 6.0 + elapsed * 0.9));
          let caustics = pow(clamp(0.5 + 0.28 * (w1 + w2), 0.0, 1.0), 3.0);
          let depthGrad = mix(0.78, 1.12, clamp(1.0 - length(lp) * 0.16, 0.0, 1.0));
          var col = cDeck * depthGrad + toLinear(vec3<f32>(0.42, 0.88, 0.96)) * caustics * 0.28;
          col = mix(col * 0.82, col, 0.76 + 0.24 * gridLine);
          hitAlbedo = col;
          hitN = normalize(vec3<f32>(w1 * 0.05, 1.0, w2 * 0.05));
          hitRough = 0.14;
          hitMetal = 0.06;
        } else if (themeIdx == 2) {
          // Theme 2: Architectural City Plaza Concrete Pavers
          let noise = valueNoise(lp * 18.0);
          var col = cDeck * (0.90 + 0.14 * noise);
          col = mix(cFrame * 0.68, col, 0.68 + 0.32 * gridLine);
          col = mix(cDeck * 0.85, col, 0.65 + 0.35 * centerDot);
          hitAlbedo = col;
          hitRough = 0.64;
        } else {
          // Theme 3: Brushed Industrial Steel Workshop Floor
          let brush = valueNoise(vec2<f32>(lp.x * 28.0, lp.y * 4.0));
          var col = cDeck * (0.88 + 0.18 * brush);
          col = mix(cFrame * 0.58, col, 0.66 + 0.34 * gridLine);
          // Subtle corner rivet dots at cell corners
          let rivet = smoothstep(0.015, 0.024, length(vec2<f32>(cellEdgeX, cellEdgeZ)));
          col = mix(cFrame * 0.75, col, 0.55 + 0.45 * rivet);
          hitAlbedo = col;
          hitRough = 0.34;
          hitMetal = 0.22;
        }

        let innerEdge = smoothstep(-0.10, 0.0, dBoard);
        hitAlbedo *= mix(1.0, 0.66, innerEdge);
        hitKind = 0;

        // Graphic Highlight: Radial completion shimmer wave expanding across the board on solve!
        if (phase == 1 && victoryT < 0.98) {
          let distCenter = length(lp);
          let ring = 1.0 - smoothstep(0.0, 0.32, abs(distCenter - waveRad));
          hitEmissive += mix(cJade, cGold, 0.4) * ring * (1.0 - victoryT) * 0.45;
        }
      } else if (dFrame <= 0.0) {
        let grain = valueNoise(lp * 12.0);
        hitAlbedo = cFrame * (0.90 + 0.20 * grain);
        hitRough = 0.36;
        hitKind = 1;
      } else {
        // Atmospheric surrounding background surface
        let weave = sin(p.x * 22.0) * sin(p.z * 22.0) * 0.04;
        let vig = clamp(1.0 - length(lp) * 0.075, 0.36, 1.0);
        hitAlbedo = cFrame * (0.48 + weave) * vig;
        hitRough = 0.62;
        hitKind = 0;
      }

      // PC Hover Corridor Guide Rail (for empty hovered candidate corridors!)
      if (hovEdge >= 0 && hovEdge < edgeCount && scene.h4.x < 0.5) {
        let he = scene.edges[hovEdge];
        if (i32(he.info.x + 0.5) == 0) {
          let dHov = sdSegment(p.xz, he.geom.xy, he.geom.zw);
          if (dHov < cellSize * 0.13) {
            let mask = 1.0 - smoothstep(cellSize * 0.04, cellSize * 0.13, dHov);
            hitEmissive += cGold * mask * 0.36;
          }
        }
      }

      // Live rubber-band drag preview guide
      if (scene.h4.x > 0.5) {
        let pA = scene.h4.yz;
        let pB = vec2<f32>(scene.h4.w, scene.h5.x);
        let dDrag = sdSegment(p.xz, pA, pB);
        if (dDrag < cellSize * 0.14) {
          let dragCol = select(cCrimson, cGold, scene.h5.y > 0.5);
          let pulse = 0.65 + 0.35 * sin(elapsed * 12.0);
          let mask = 1.0 - smoothstep(cellSize * 0.05, cellSize * 0.14, dDrag);
          hitEmissive += dragCol * mask * 0.55 * pulse;
        }
      }
    }
  }

  // Board-volume bounding box early-out
  let boardVolHit = intersectAABB(
    ro,
    invRd,
    vec3<f32>(-halfW - 0.24, 0.0, boardOffZ - halfH - 0.24),
    vec3<f32>( halfW + 0.24, 0.26, boardOffZ + halfH + 0.24),
  );
  if (boardVolHit.x <= boardVolHit.y && boardVolHit.y > 0.0) {

  // -------------------------------------------------------------------------
  // 2. Raised 3D Themed Frame Rails
  // -------------------------------------------------------------------------
  {
    let outerX = halfW + 0.19;
    let outerZ = halfH + 0.19;
    let innerX = halfW + 0.06;
    let innerZ = halfH + 0.06;
    let fh : f32 = 0.068;
    var fmins = array<vec3<f32>, 4>(
      vec3<f32>(-outerX, 0.0, boardOffZ - outerZ),
      vec3<f32>(-outerX, 0.0, boardOffZ + innerZ),
      vec3<f32>(-outerX, 0.0, boardOffZ - innerZ),
      vec3<f32>( innerX, 0.0, boardOffZ - innerZ),
    );
    var fmaxs = array<vec3<f32>, 4>(
      vec3<f32>( outerX, fh, boardOffZ - innerZ),
      vec3<f32>( outerX, fh, boardOffZ + outerZ),
      vec3<f32>(-innerX, fh, boardOffZ + innerZ),
      vec3<f32>( outerX, fh, boardOffZ + innerZ),
    );
    for (var fi : i32 = 0; fi < 4; fi = fi + 1) {
      let tBox = intersectAABB(ro, invRd, fmins[fi], fmaxs[fi]);
      if (tBox.x > 0.0 && tBox.x <= tBox.y && tBox.x < bestT) {
        bestT = tBox.x;
        let hp = ro + rd * tBox.x;
        hitN = boxNormal(hp, fmins[fi], fmaxs[fi]);
        let grain = valueNoise(hp.xz * 14.0);
        hitAlbedo = cFrame * (0.95 + 0.25 * grain);
        hitRough = select(0.34, 0.26, themeIdx == 3);
        hitMetal = select(0.05, 0.45, themeIdx == 3);
        hitEmissive = vec3<f32>(0.0);
        let lp = abs(vec2<f32>(hp.x, hp.z - boardOffZ));
        if (lp.x > innerX + 0.01 && lp.y > innerZ + 0.01) {
          if (themeIdx == 3) {
            // Factory hazard diagonal corner stripes!
            let stripe = step(0.5, fract((lp.x + lp.y) * 16.0));
            hitAlbedo = mix(toLinear(vec3<f32>(0.12, 0.12, 0.13)), cGold, stripe);
            hitRough = 0.30;
          } else {
            let pinD = length(lp - vec2<f32>(innerX + 0.065, innerZ + 0.065));
            if (pinD < 0.028) {
              hitAlbedo = cGold;
              hitMetal = 0.85;
              hitRough = 0.18;
            }
          }
        }
        hitKind = 1;
      }
    }
  }

  // -------------------------------------------------------------------------
  // 3. 3D Themed Tracks (Conveyors / Waterways / Asphalt Roads / Rollers)
  // -------------------------------------------------------------------------
  let laneOffset = cellSize * 0.115;
  let laneHalfW = cellSize * 0.075;
  let beltHeight : f32 = 0.044;
  let beltSpeed = select(0.55, 0.95, phase == 1);

  for (var i : i32 = 0; i < edgeCount; i = i + 1) {
    let ed = scene.edges[i];
    let cnt = i32(ed.info.x + 0.5);
    if (cnt <= 0) {
      continue;
    }
    let anim = clamp(ed.info.y, 0.05, 1.0);
    let flash = ed.info.z;
    let eflags = i32(ed.info.w + 0.5);
    let isHoveredEdge = (eflags & 1) != 0;

    let a = ed.geom.xy;
    let b = ed.geom.zw;
    let mid = (a + b) * 0.5;
    let halfSpan = (b - a) * 0.5 * anim;
    let p0 = mid - halfSpan;
    let p1 = mid + halfSpan;
    let isHoriz = abs(b.x - a.x) >= abs(b.y - a.y);

    for (var lane : i32 = 0; lane < cnt; lane = lane + 1) {
      var off : f32 = 0.0;
      var dirSign : f32 = 1.0;
      if (cnt == 2) {
        off = select(laneOffset, -laneOffset, lane == 0);
        dirSign = select(-1.0, 1.0, lane == 0);
      }

      var bmin : vec3<f32>;
      var bmax : vec3<f32>;
      if (isHoriz) {
        let cz = a.y + off;
        bmin = vec3<f32>(min(p0.x, p1.x), 0.0, cz - laneHalfW);
        bmax = vec3<f32>(max(p0.x, p1.x), beltHeight, cz + laneHalfW);
      } else {
        let cx = a.x + off;
        bmin = vec3<f32>(cx - laneHalfW, 0.0, min(p0.y, p1.y));
        bmax = vec3<f32>(cx + laneHalfW, beltHeight, max(p0.y, p1.y));
      }

      let tBelt = intersectAABB(ro, invRd, bmin, bmax);
      if (tBelt.x > 0.0 && tBelt.x <= tBelt.y && tBelt.x < bestT) {
        bestT = tBelt.x;
        let hp = ro + rd * tBelt.x;
        hitN = boxNormal(hp, bmin, bmax);
        hitKind = 2;
        hitEmissive = vec3<f32>(0.0);

        var across : f32;
        var along : f32;
        if (isHoriz) {
          across = abs(hp.z - (a.y + off)) / laneHalfW;
          along = hp.x;
        } else {
          across = abs(hp.x - (a.x + off)) / laneHalfW;
          along = hp.z;
        }

        if (themeIdx == 0) {
          // Wood + Sushi: Brushed stainless steel rails + slatted dark conveyor belt
          if (across > 0.74) {
            hitAlbedo = toLinear(vec3<f32>(0.76, 0.79, 0.84));
            hitMetal = 0.85;
            hitRough = 0.22;
          } else {
            let slatPhase = fract(along * 16.0 - elapsed * beltSpeed * 3.8 * dirSign);
            let slatGroove = smoothstep(0.06, 0.16, slatPhase) * smoothstep(0.94, 0.84, slatPhase);
            var trackCol = cTrack * (0.62 + 0.52 * slatGroove);
            let chev = abs(fract((along - elapsed * beltSpeed * 0.24 * dirSign) * 5.0) - 0.5);
            if (across < 0.24 && chev < 0.08) {
              trackCol = mix(trackCol, select(cGold * 0.55, cJade * 0.75, phase == 1), 0.45);
            }
            hitAlbedo = trackCol;
            hitMetal = 0.12;
            hitRough = 0.48;
          }
        } else if (themeIdx == 1) {
          // Water + Fish: Warm cedar dock bumpers flanking flowing turquoise canal water!
          if (across > 0.72) {
            hitAlbedo = toLinear(vec3<f32>(0.64, 0.46, 0.28));
            hitMetal = 0.02;
            hitRough = 0.52;
          } else {
            let ripple = sin(along * 22.0 - elapsed * beltSpeed * 5.2 * dirSign) * 0.5 + 0.5;
            let foam = smoothstep(0.75, 0.96, ripple) * (1.0 - across);
            hitAlbedo = mix(cTrack, toLinear(vec3<f32>(0.44, 0.90, 0.96)), foam * 0.45 + 0.12);
            hitMetal = 0.06;
            hitRough = 0.16;
          }
        } else if (themeIdx == 2) {
          // Roads + Cars: Concrete curb shoulders + matte asphalt + crisp dashed road stripes!
          if (across > 0.80) {
            hitAlbedo = toLinear(vec3<f32>(0.74, 0.76, 0.78));
            hitMetal = 0.02;
            hitRough = 0.65;
          } else {
            var roadCol = cTrack * (0.86 + 0.16 * valueNoise(hp.xz * 42.0));
            let dash = step(0.45, fract(along * 7.5));
            if (across < 0.13 && dash > 0.5) {
              roadCol = mix(toLinear(vec3<f32>(0.96, 0.94, 0.88)), cGold, select(0.0, 0.7, cnt == 2));
            }
            hitAlbedo = roadCol;
            hitMetal = 0.02;
            hitRough = 0.72;
          }
        } else {
          // Factory + Packages: Yellow hazard rails + ribbed steel industrial rollers!
          if (across > 0.74) {
            let haz = step(0.5, fract(along * 12.0));
            hitAlbedo = mix(toLinear(vec3<f32>(0.22, 0.24, 0.26)), cGold, haz * 0.85);
            hitMetal = 0.45;
            hitRough = 0.30;
          } else {
            let roller = sin((along * 26.0 - elapsed * beltSpeed * 5.0 * dirSign) * 2.0) * 0.5 + 0.5;
            hitAlbedo = mix(cTrack * 0.65, toLinear(vec3<f32>(0.68, 0.72, 0.76)), roller * 0.62);
            hitMetal = 0.65;
            hitRough = 0.26;
          }
        }

        if (isHoveredEdge) {
          hitEmissive += cGold * 0.18;
        }
        if (flash > 0.01) {
          let pulse = 0.5 + 0.5 * sin(elapsed * 28.0);
          hitEmissive += cCrimson * clamp(flash * 1.4, 0.0, 1.0) * (0.55 + 0.45 * pulse);
        }
      }
    }
  }

  // -------------------------------------------------------------------------
  // 3b. Special Props: 3D Roadblocks (kind=1) & Passthrough Overpasses (kind=2)
  // -------------------------------------------------------------------------
  let tableApproxP = ro + rd * bestT;
  for (var i : i32 = 0; i < propCount; i = i + 1) {
    let pr = scene.props[i];
    let px = pr.pos.x;
    let pz = pr.pos.z;
    let cs = pr.pos.w;
    let kind = i32(pr.info.x + 0.5);
    let pflags = i32(pr.info.y + 0.5);
    if (abs(tableApproxP.x - px) > cs * 0.62 || abs(tableApproxP.z - pz) > cs * 0.62) {
      continue;
    }

    if (kind == 1) {
      // ROADBLOCK: Impassable 3D obstacle themed per world!
      let hs = cs * 0.34;
      let bmin = vec3<f32>(px - hs, 0.0, pz - hs);
      let bmax = vec3<f32>(px + hs, 0.095, pz + hs);
      let tRb = intersectAABB(ro, invRd, bmin, bmax);
      if (tRb.x > 0.0 && tRb.x <= tRb.y && tRb.x < bestT) {
        bestT = tRb.x;
        let hp = ro + rd * tRb.x;
        hitN = boxNormal(hp, bmin, bmax);
        hitKind = 5;
        hitEmissive = vec3<f32>(0.0);
        let lx = (hp.x - px) / hs;
        let lz = (hp.z - pz) / hs;

        if (themeIdx == 0) {
          // Carved dark cedar & moss garden block
          let moss = smoothstep(0.2, 0.7, valueNoise(hp.xz * 18.0));
          hitAlbedo = mix(toLinear(vec3<f32>(0.24, 0.17, 0.13)), toLinear(vec3<f32>(0.26, 0.46, 0.24)), moss * step(0.06, hp.y));
          hitRough = 0.62;
          hitMetal = 0.0;
        } else if (themeIdx == 1) {
          // Craggy lagoon reef boulder
          let rock = valueNoise(hp.xz * 22.0);
          hitAlbedo = toLinear(vec3<f32>(0.36, 0.40, 0.42)) * (0.78 + 0.38 * rock);
          hitRough = 0.74;
          hitMetal = 0.0;
        } else if (themeIdx == 2) {
          // Orange & white diagonal traffic barricade
          let stripe = step(0.5, fract((lx + lz) * 2.5));
          hitAlbedo = mix(toLinear(vec3<f32>(0.94, 0.94, 0.92)), toLinear(vec3<f32>(0.96, 0.42, 0.10)), stripe);
          hitRough = 0.42;
          hitMetal = 0.04;
        } else {
          // Industrial steel X-braced cargo crate
          let xMark = min(abs(lx - lz), abs(lx + lz));
          let border = max(abs(lx), abs(lz));
          let rib = step(0.76, border) + (1.0 - step(0.18, xMark));
          hitAlbedo = mix(toLinear(vec3<f32>(0.42, 0.36, 0.28)), toLinear(vec3<f32>(0.22, 0.24, 0.26)), clamp(rib, 0.0, 1.0));
          hitRough = 0.45;
          hitMetal = 0.32;
        }
      }
    } else if (kind == 2) {
      // PASSTHROUGH OVERPASS: Elevated horizontal bridge deck spanning over the vertical underpass!
      let bridgeW = cs * 0.48;
      let bridgeD = cs * 0.24;
      let bmin = vec3<f32>(px - bridgeW, 0.046, pz - bridgeD);
      let bmax = vec3<f32>(px + bridgeW, 0.092, pz + bridgeD);
      let tBr = intersectAABB(ro, invRd, bmin, bmax);
      if (tBr.x > 0.0 && tBr.x <= tBr.y && tBr.x < bestT) {
        bestT = tBr.x;
        let hp = ro + rd * tBr.x;
        hitN = boxNormal(hp, bmin, bmax);
        hitKind = 5;
        let across = abs(hp.z - pz) / bridgeD;
        let hasCross = (pflags & 3) == 3;
        if (across > 0.74) {
          // Bright architectural bridge side guardrails
          hitAlbedo = select(cGold, toLinear(vec3<f32>(0.88, 0.90, 0.94)), themeIdx == 2);
          hitMetal = 0.72;
          hitRough = 0.24;
          hitEmissive = cGold * select(0.12, 0.32, hasCross);
        } else {
          // Bridge upper deck with crisp cross-arrows / deck slats
          let slats = smoothstep(0.2, 0.8, sin((hp.x - px) * 55.0) * 0.5 + 0.5);
          hitAlbedo = mix(cTrack * 0.9, cPlate * 0.75, slats * 0.35);
          hitMetal = 0.25;
          hitRough = 0.38;
          hitEmissive = select(vec3<f32>(0.0), cJade * 0.14, hasCross);
        }
      }
    }
  }

  // -------------------------------------------------------------------------
  // 4. 3D Stations (Dashed Capacity Ring, Countdown, Limitless ∞, Port Guards)
  // -------------------------------------------------------------------------
  let tableApprox = ro + rd * bestT;
  for (var i : i32 = 0; i < nodeCount; i = i + 1) {
    let nd = scene.nodes[i];
    let cx = nd.pos.x;
    let liftY = nd.pos.y;
    let cz = nd.pos.z;
    let r = nd.pos.w;
    if (abs(tableApprox.x - cx) > r + 0.09 || abs(tableApprox.z - cz) > r + 0.09) {
      continue;
    }
    let y0 = liftY;
    let y1 = liftY + 0.082;

    let cylHit = intersectCylinderY(ro, rd, cx, cz, y0, y1, r);
    if (cylHit.x < bestT) {
      bestT = cylHit.x;
      let hp = ro + rd * cylHit.x;
      let localX = hp.x - cx;
      let localZ = hp.z - cz;
      let radN = length(vec2<f32>(localX, localZ)) / r;

      let capCount  = i32(nd.info.x + 0.5);
      let connected = i32(nd.info.y + 0.5);
      let remaining = max(0, capCount - connected);
      let flags     = i32(nd.info.z + 0.5);
      let timer     = nd.info.w;

      let isSelected  = (flags & 1) != 0;
      let isSatisfied = (flags & 2) != 0;
      let isIsolated  = (flags & 4) != 0;
      let isError     = (flags & 8) != 0;
      let isNeighbor  = (flags & 16) != 0;
      let isLimitless = (flags & 32) != 0;
      let dirMask     = (flags >> 6) & 15;
      let isHovered   = (flags & 1024) != 0;

      hitKind = 3;
      hitEmissive = vec3<f32>(0.0);

      if (cylHit.y > 0.5) {
        let rimSlope = smoothstep(0.55, 0.96, radN) * 0.22;
        let radialDir = normalize(vec2<f32>(localX, localZ) + vec2<f32>(1e-5, 0.0));
        hitN = normalize(vec3<f32>(-radialDir.x * rimSlope, 1.0, -radialDir.y * rimSlope));

        var col = cPlate;
        hitRough = select(0.18, 0.36, themeIdx == 1 || themeIdx == 2);
        hitMetal = select(0.04, 0.25, themeIdx == 3);
        col *= mix(0.95, 1.02, smoothstep(0.0, 0.62, radN));

        if (radN > 0.91) {
          col = mix(col, cPlate * 0.80, smoothstep(0.91, 1.0, radN));
        }

        // --- OUTER CAPACITY RING (Dashed for numbered nodes; Continuous Golden/Jade Halo for Limitless ∞) ---
        let ang = atan2(localX, -localZ); // 0 at North (-Z), clockwise (+X)
        let normAng = fract(ang / TWO_PI + 1.0);

        if (radN >= 0.63 && radN <= 0.87) {
          let radialFade = smoothstep(0.63, 0.66, radN) * smoothstep(0.87, 0.84, radN);
          if (isLimitless) {
            // Limitless Node (∞): Smooth unbroken shimmering gold -> emerald halo
            let shimmer = 0.85 + 0.15 * sin(ang * 4.0 + elapsed * 3.5);
            let ringCol = select(cGold * shimmer, cJade * shimmer, isSatisfied);
            col = mix(col, ringCol, radialFade);
            hitEmissive += ringCol * radialFade * select(0.24, 0.34, isSatisfied);
          } else {
            let segF = normAng * f32(max(capCount, 1));
            let segIdx = i32(floor(segF));
            let segLocal = fract(segF);
            let gapFrac = select(0.11, 0.15, capCount <= 2);
            let edgeFade = smoothstep(gapFrac * 0.45, gapFrac * 0.72, segLocal) *
                           smoothstep(1.0 - gapFrac * 0.45, 1.0 - gapFrac * 0.72, segLocal);
            let segMask = edgeFade * radialFade;

            let isFilled = segIdx < connected;
            var segCol : vec3<f32>;
            if (isFilled) {
              segCol = select(cActive, cJade, isSatisfied);
              if (isIsolated) {
                segCol = mix(cGold, cCrimson, 0.5 + 0.5 * sin(elapsed * 8.0));
              }
              hitEmissive += segCol * segMask * select(0.16, 0.28, isSatisfied);
            } else {
              segCol = toLinear(vec3<f32>(0.24, 0.21, 0.19));
            }
            col = mix(col, segCol, segMask);
            hitRough = mix(hitRough, select(0.45, 0.20, isFilled), segMask);
          }
        }

        // --- DIRECTIONAL NODE PORT GUARDS (When dirMask != 15, draw armored bumpers on closed sides!) ---
        if (dirMask != 15 && radN >= 0.83) {
          // Quadrant: N=[-45..45], E=[45..135], S=[135..225], W=[225..315]
          let qIdx = i32(floor(fract(normAng + 0.125) * 4.0)); // 0=N, 1=E, 2=S, 3=W
          let qBit = 1 << u32(qIdx);
          let isOpen = (dirMask & qBit) != 0;
          let rimBand = smoothstep(0.83, 0.87, radN);
          if (!isOpen) {
            // Solid dark armored bumper wall indicating closed direction
            let bumperCol = toLinear(vec3<f32>(0.11, 0.11, 0.13));
            col = mix(col, bumperCol, rimBand * 0.96);
            hitRough = 0.28;
            hitMetal = 0.45;
          } else {
            // Subtle bright gold/steel docking notch in the center of each open direction
            let qLocal = abs(fract(fract(normAng + 0.125) * 4.0) - 0.5);
            if (qLocal < 0.14) {
              col = mix(col, cGold, rimBand * 0.9);
              hitEmissive += cGold * rimBand * 0.26;
            }
          }
        }

        // --- CENTER GLYPH: Limitless (∞) or Countdown Numeral (1..8) or Checkmark (0) ---
        let q = vec2<f32>(localX / (r * 0.64), -localZ / (r * 0.64));
        var dGlyph : f32;
        if (isLimitless) {
          dGlyph = sdInfinity(q);
        } else {
          dGlyph = sdDigit(q, remaining);
        }
        let strokeW : f32 = select(0.088, 0.078, isLimitless);
        let glyphMask = 1.0 - smoothstep(strokeW - 0.025, strokeW + 0.025, dGlyph);
        if (glyphMask > 0.01) {
          var inkCol = toLinear(vec3<f32>(0.10, 0.09, 0.09));
          if (isLimitless) {
            inkCol = select(toLinear(vec3<f32>(0.68, 0.48, 0.08)), cJade * 0.94, isSatisfied);
            hitEmissive += inkCol * glyphMask * 0.22;
          } else if (isSatisfied) {
            inkCol = cJade * 0.92;
            hitEmissive += cJade * glyphMask * 0.18;
          }
          if (isIsolated) {
            inkCol = cCrimson;
          }
          col = mix(col, inkCol, glyphMask);
          hitRough = mix(hitRough, 0.30, glyphMask);
        }

        // Selection, PC Hover & Neighbor highlights
        if (isSelected && radN > 0.87) {
          let rimGlow = smoothstep(0.87, 0.95, radN);
          col = mix(col, cGold, rimGlow * 0.9);
          hitEmissive += cGold * rimGlow * 0.55;
        } else if (isHovered && radN > 0.87) {
          let rimGlow = smoothstep(0.87, 0.95, radN);
          hitEmissive += cGold * rimGlow * 0.38;
        } else if (isNeighbor && radN > 0.88) {
          let cue = smoothstep(0.88, 0.96, radN);
          hitEmissive += cGold * cue * 0.25;
        }

        if (isError) {
          let rimErr = smoothstep(0.55, 0.95, radN);
          hitEmissive += cCrimson * rimErr * clamp(timer * 1.8, 0.0, 1.0) * 0.75;
        }

        if (phase == 1) {
          let wave = 0.5 + 0.5 * sin(elapsed * 4.5 - (cx + cz) * 1.4);
          hitEmissive += cJade * 0.08 * wave;
        }

        hitAlbedo = col;
      } else {
        hitN = normalize(vec3<f32>(localX, 0.15, localZ));
        let hFrac = (hp.y - y0) / max(y1 - y0, 1e-4);
        var wallCol = mix(cFrame * 0.85, cPlate * 0.86, smoothstep(0.22, 0.38, hFrac));
        if (isSelected || isHovered) {
          wallCol = mix(wallCol, cGold, 0.42);
          hitEmissive += cGold * 0.22;
        } else if (isSatisfied) {
          wallCol = mix(wallCol, cJade, 0.22);
        }
        if (isError) {
          hitEmissive += cCrimson * clamp(timer * 1.6, 0.0, 1.0) * 0.55;
        }
        hitAlbedo = wallCol;
        hitRough = 0.24;
        hitMetal = 0.08;
      }
    }
  }

  // -------------------------------------------------------------------------
  // 5. 3D Animated Theme Travelers (Sushi / Koi Fish / Cars / Gift Packages)
  // -------------------------------------------------------------------------
  if (travCount > 0) {
    for (var i : i32 = 0; i < travCount; i = i + 1) {
      let tr = scene.travelers[i];
      let sc = tr.info.y;
      if (sc <= 0.01) {
        continue;
      }
      let pos = tr.pos.xyz;
      let yaw = tr.pos.w;
      let variant = i32(tr.info.x + 0.5);
      let glow = tr.info.z;
      let tPhase = tr.info.w;

      let isHorizT = abs(cos(yaw)) > 0.5;
      let dirSignT = select(select(-1.0, 1.0, sin(yaw) >= 0.0), select(-1.0, 1.0, cos(yaw) >= 0.0), isHorizT);

      let alongH = select(0.048, 0.072, isHorizT) * sc;
      let acrossH = select(0.072, 0.048, isHorizT) * sc;
      let shH = select(0.052, 0.064, themeIdx >= 2) * sc;

      let bmin = vec3<f32>(pos.x - alongH, pos.y - 0.020, pos.z - acrossH);
      let bmax = vec3<f32>(pos.x + alongH, pos.y + shH, pos.z + acrossH);
      let tTrav = intersectAABB(ro, invRd, bmin, bmax);
      if (tTrav.x > 0.0 && tTrav.x <= tTrav.y && tTrav.x < bestT) {
        let hp = ro + rd * tTrav.x;
        let lp = (hp - pos) / max(sc, 0.1);
        // Local coordinates: lx = forward along heading, lz = sideways across track
        let lx = select(lp.z, lp.x, isHorizT) * dirSignT;
        let lz = select(-lp.x, lp.z, isHorizT) * dirSignT;

        if (themeIdx == 0) {
          // --- THEME 0: SUSHI (Salmon, Tuna, Tamago, Maki) ---
          let ellip = (lx / 0.068) * (lx / 0.068) + (lz / 0.046) * (lz / 0.046);
          if (ellip <= 1.05) {
            bestT = tTrav.x;
            hitKind = 4;
            hitN = normalize(boxNormal(hp, bmin, bmax) + vec3<f32>(lp.x * 4.5, 0.35, lp.z * 4.5));
            hitMetal = 0.02;
            let riceCol   = toLinear(vec3<f32>(0.98, 0.96, 0.91));
            let noriCol   = toLinear(vec3<f32>(0.08, 0.13, 0.09));
            let salmonCol = toLinear(vec3<f32>(0.97, 0.43, 0.24));
            let tunaCol   = toLinear(vec3<f32>(0.78, 0.11, 0.16));
            let tamagoCol = toLinear(vec3<f32>(0.98, 0.78, 0.20));
            let avoCol    = toLinear(vec3<f32>(0.38, 0.76, 0.30));

            if (hp.y < pos.y - 0.004) {
              hitAlbedo = toLinear(vec3<f32>(0.18, 0.20, 0.24));
              hitRough = 0.20;
            } else if (variant == 3) {
              let mr = length(vec2<f32>(lx, lz));
              if (mr > 0.036) { hitAlbedo = noriCol; hitRough = 0.65; }
              else if (mr > 0.018) { hitAlbedo = riceCol; hitRough = 0.52; }
              else { hitAlbedo = mix(salmonCol, avoCol, step(0.0, lx)); hitRough = 0.24; }
            } else if (hp.y < pos.y + 0.022 * sc) {
              hitAlbedo = select(riceCol, noriCol, abs(lx) < 0.013 && variant != 1);
              hitRough = 0.55;
            } else if (variant == 0) {
              let stripe = smoothstep(0.65, 0.92, sin((lx * 2.0 + lz * 1.2) * 95.0));
              hitAlbedo = mix(salmonCol, toLinear(vec3<f32>(1.0, 0.84, 0.74)), stripe * 0.42);
              hitRough = 0.14;
            } else if (variant == 1) {
              hitAlbedo = tunaCol;
              hitRough = 0.12;
            } else {
              hitAlbedo = select(tamagoCol, noriCol, abs(lx) < 0.014);
              hitRough = select(0.28, 0.62, abs(lx) < 0.014);
            }
            hitEmissive = hitAlbedo * glow * 0.30;
          }
        } else if (themeIdx == 1) {
          // --- THEME 1: SWIMMING 3D KOI & GOLDFISH WITH TAIL WIGGLE ---
          let wiggle = sin(tPhase - lx * 28.0) * 0.012 * clamp((0.03 - lx) * 14.0, 0.0, 1.0);
          let wlz = lz - wiggle;
          // Tapered fish silhouette: fuller head at lx > 0, slim tail flare at lx < -0.04
          let halfWidth = select(0.032 * clamp(1.0 - abs(lx - 0.012) * 14.0, 0.18, 1.0), 0.024, lx < -0.042);
          if (abs(wlz) <= halfWidth && lx >= -0.068 && lx <= 0.068) {
            bestT = tTrav.x;
            hitKind = 4;
            hitN = normalize(boxNormal(hp, bmin, bmax) + vec3<f32>(lp.x * 5.0, 0.45, lp.z * 5.0));
            hitRough = 0.14;
            hitMetal = 0.05;
            let koiWhite  = toLinear(vec3<f32>(0.98, 0.96, 0.92));
            let koiOrange = toLinear(vec3<f32>(0.98, 0.42, 0.14));
            let koiGold   = toLinear(vec3<f32>(0.98, 0.78, 0.16));
            let koiRed    = toLinear(vec3<f32>(0.90, 0.16, 0.16));
            let spot = smoothstep(0.35, 0.55, valueNoise(vec2<f32>(lx * 24.0 + f32(variant) * 3.1, wlz * 24.0)));
            if (variant == 0) { hitAlbedo = mix(koiWhite, koiOrange, spot); }
            else if (variant == 1) { hitAlbedo = mix(koiOrange, koiRed, spot); }
            else if (variant == 2) { hitAlbedo = koiGold; }
            else { hitAlbedo = mix(koiWhite, koiRed, spot); }
            hitEmissive = hitAlbedo * (0.08 + glow * 0.30);
          }
        } else if (themeIdx == 2) {
          // --- THEME 2: MINIATURE 3D CARS & TAXIS WITH HEADLIGHTS & TAILLIGHTS ---
          let bodyMask = abs(lx) <= 0.066 && abs(lz) <= 0.038;
          if (bodyMask) {
            bestT = tTrav.x;
            hitKind = 4;
            hitN = normalize(boxNormal(hp, bmin, bmax) + vec3<f32>(0.0, 0.15, 0.0));
            hitMetal = 0.35;
            hitRough = 0.18;
            hitEmissive = vec3<f32>(0.0);

            var paint = toLinear(vec3<f32>(0.92, 0.22, 0.22)); // Ruby coupe
            if (variant == 1) { paint = toLinear(vec3<f32>(0.98, 0.78, 0.14)); } // Yellow cab
            else if (variant == 2) { paint = toLinear(vec3<f32>(0.18, 0.56, 0.94)); } // Cobalt sedan
            else if (variant == 3) { paint = toLinear(vec3<f32>(0.22, 0.80, 0.54)); } // Mint EV

            let isCabin = abs(lx + 0.004) < 0.028 && abs(lz) < 0.028 && hp.y > pos.y + 0.028 * sc;
            let isWindshield = abs(lx - 0.020) < 0.010 && abs(lz) < 0.026 && hp.y > pos.y + 0.020 * sc;
            if (isWindshield) {
              hitAlbedo = toLinear(vec3<f32>(0.16, 0.24, 0.34));
              hitRough = 0.08;
              hitMetal = 0.65;
            } else if (isCabin) {
              hitAlbedo = paint * 1.05;
            } else {
              hitAlbedo = paint;
            }
            // Glowing headlights (front lx > 0.052) & red brake lights (rear lx < -0.052)
            if (lx > 0.054 && abs(lz) > 0.012 && abs(lz) < 0.030) {
              hitEmissive = toLinear(vec3<f32>(1.0, 0.96, 0.78)) * 0.95;
            } else if (lx < -0.054 && abs(lz) > 0.012 && abs(lz) < 0.030) {
              hitEmissive = toLinear(vec3<f32>(1.0, 0.14, 0.14)) * 0.85;
            }
            hitEmissive += paint * glow * 0.25;
          }
        } else {
          // --- THEME 3: 3D GIFT PACKAGES & KRAFT PARCELS WITH RIBBONS ---
          let boxMask = abs(lx) <= 0.052 && abs(lz) <= 0.044;
          if (boxMask) {
            bestT = tTrav.x;
            hitKind = 4;
            hitN = boxNormal(hp, bmin, bmax);
            hitMetal = 0.05;
            hitRough = 0.42;
            var wrapCol = toLinear(vec3<f32>(0.76, 0.58, 0.38)); // Kraft shipping box
            var ribCol  = toLinear(vec3<f32>(0.92, 0.86, 0.70)); // Packing tape
            if (variant == 0) {
              wrapCol = toLinear(vec3<f32>(0.88, 0.22, 0.22)); // Festive vermilion gift
              ribCol  = toLinear(vec3<f32>(0.98, 0.82, 0.26)); // Gold ribbon
            } else if (variant == 1) {
              wrapCol = toLinear(vec3<f32>(0.18, 0.64, 0.42)); // Pine gift box
              ribCol  = toLinear(vec3<f32>(0.98, 0.95, 0.88)); // Cream ribbon
            } else if (variant == 2) {
              wrapCol = toLinear(vec3<f32>(0.22, 0.48, 0.82)); // Royal blue parcel
              ribCol  = toLinear(vec3<f32>(0.96, 0.76, 0.28)); // Gold ribbon
            }
            let isRibbon = abs(lx) < 0.010 || abs(lz) < 0.010;
            hitAlbedo = select(wrapCol, ribCol, isRibbon);
            hitRough = select(0.45, 0.18, isRibbon);
            hitEmissive = hitAlbedo * glow * 0.30;
          }
        }
      }
    }
  }
  } // end boardVolHit AABB early-out

  // -------------------------------------------------------------------------
  // 6. Physically-Based Linear Lighting, Shadows & Specular Sheen
  // -------------------------------------------------------------------------
  let hitPos = ro + rd * bestT;
  let V = -rd;
  let L = sunDir;
  let H = normalize(L + V);

  let NdotL = max(dot(hitN, L), 0.0);
  let NdotV = max(dot(hitN, V), 0.001);
  let NdotH = max(dot(hitN, H), 0.0);

  var shadow : f32 = 1.0;
  if (hitKind == 0 || hitKind == 1) {
    shadow = computeTableShadow(hitPos, sunDir, halfW, halfH, boardOffZ);
  }

  // Theme-calibrated overhead mood lighting
  var keyCol = vec3<f32>(1.28, 1.18, 1.04);
  var fillCol = vec3<f32>(0.26, 0.30, 0.38);
  if (themeIdx == 1) {
    keyCol = vec3<f32>(1.18, 1.24, 1.28);
    fillCol = vec3<f32>(0.24, 0.38, 0.46);
  } else if (themeIdx == 2) {
    keyCol = vec3<f32>(1.20, 1.20, 1.24);
    fillCol = vec3<f32>(0.28, 0.30, 0.36);
  } else if (themeIdx == 3) {
    keyCol = vec3<f32>(1.24, 1.18, 1.10);
    fillCol = vec3<f32>(0.28, 0.28, 0.32);
  }

  let bounce = cDeck * 0.14;
  let f0 = mix(vec3<f32>(0.04), hitAlbedo, hitMetal);
  let fresnel = f0 + (vec3<f32>(1.0) - f0) * pow(1.0 - NdotV, 5.0);
  let shininess = mix(110.0, 12.0, hitRough * hitRough);
  let specNorm = (shininess + 8.0) / (8.0 * PI);
  let spec = fresnel * pow(NdotH, shininess) * specNorm * NdotL * shadow;

  let diffWeight = (1.0 - hitMetal) * (1.0 - fresnel * 0.5);
  let direct = (hitAlbedo * diffWeight * NdotL * shadow + spec) * keyCol;
  let ambient = hitAlbedo * (fillCol * (0.55 + 0.45 * hitN.y) + bounce) * (0.45 + 0.55 * shadow);

  var color = direct + ambient + hitEmissive;

  let vig = 1.0 - dot(ndc * vec2<f32>(0.36, 0.26), ndc * vec2<f32>(0.36, 0.26));
  color *= clamp(vig, 0.74, 1.05);

  color = acesToneMap(color);
  color = sqrt(clamp(color, vec3<f32>(0.0), vec3<f32>(1.0)));
  return vec4<f32>(color, 1.0);
}
