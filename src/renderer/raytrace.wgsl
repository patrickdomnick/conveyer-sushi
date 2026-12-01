// Conveyor Sushi — Real-Time WebGPU WGSL Analytical Raytracer
// Linear-Space PBR (sRGB -> toLinear() -> Lighting -> ACES -> sqrt)

struct RenderUniforms {
  resolution : vec2<f32>,
  time       : f32,
  pad0       : f32,
};

struct NodeItem {
  pos  : vec4<f32>, // wx, liftY, wz, radius
  info : vec4<f32>, // target, connected, flags, timer
};

struct EdgeItem {
  geom : vec4<f32>, // x0, z0, x1, z1
  info : vec4<f32>, // count (0/1/2), animProgress, flashTimer, styleSeed
};

struct SushiItem {
  pos  : vec4<f32>, // wx, wy, wz, yawAngle
  info : vec4<f32>, // kind (0..3), scale, glow, edgeIdx
};

// Exact 1600-float ABI parity with sim/engine.go and src/main.ts (SCENE_BUFFER_BYTES = 1600 * 4)
struct SceneData {
  h0    : vec4<f32>, // elapsedSec, gridCols, gridRows, cellSize
  h1    : vec4<f32>, // boardCenterX, boardCenterZ, nodeCount, edgeCount
  h2    : vec4<f32>, // selectedNodeIdx, phase, themeIdx, victoryT
  h3    : vec4<f32>, // sunDirX, sunDirY, sunDirZ, daylightFactor
  h4    : vec4<f32>, // dragActive, dragFromX, dragFromZ, dragToX
  h5    : vec4<f32>, // dragToZ, dragValid, dragTargetIdx, connectedRatio
  h6    : vec4<f32>, // alertKind, alertTimer, isolatedFlash, moveCount
  h7    : vec4<f32>, // boardHalfW, boardHalfH, sushiActiveCount, reserved
  pal   : array<vec4<f32>, 8>,
  nodes : array<NodeItem, 64>,
  edges : array<EdgeItem, 96>,
  sushi : array<SushiItem, 32>,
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
// 2D Distance Helpers for Crisp Procedural Countdown Numerals (1..8) & Check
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

// Returns signed distance to crisp geometric numeral d in [1..8] or checkmark (d == 0)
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
    // Crisp checkmark emblem when station is fully satisfied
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
    let s1 = sdSegment(p, tl, tr);
    let s2 = sdSegment(p, tr, mr);
    let s3 = sdSegment(p, mr, ml);
    let s4 = sdSegment(p, ml, bl);
    let s5 = sdSegment(p, bl, br);
    return min(min(s1, s2), min(s3, min(s4, s5)));
  }
  if (digit == 3) {
    let s1 = sdSegment(p, tl, tr);
    let s2 = sdSegment(p, tr, br);
    let s3 = sdSegment(p, vec2<f32>(-0.16, 0.0), mr);
    let s4 = sdSegment(p, bl, br);
    return min(min(s1, s2), min(s3, s4));
  }
  if (digit == 4) {
    let s1 = sdSegment(p, tl, ml);
    let s2 = sdSegment(p, ml, mr);
    let s3 = sdSegment(p, tr, br);
    return min(s1, min(s2, s3));
  }
  if (digit == 5) {
    let s1 = sdSegment(p, tr, tl);
    let s2 = sdSegment(p, tl, ml);
    let s3 = sdSegment(p, ml, mr);
    let s4 = sdSegment(p, mr, br);
    let s5 = sdSegment(p, br, bl);
    return min(min(s1, s2), min(s3, min(s4, s5)));
  }
  if (digit == 6) {
    let s1 = sdSegment(p, tr, tl);
    let s2 = sdSegment(p, tl, bl);
    let s3 = sdSegment(p, bl, br);
    let s4 = sdSegment(p, br, mr);
    let s5 = sdSegment(p, mr, ml);
    return min(min(s1, s2), min(s3, min(s4, s5)));
  }
  if (digit == 7) {
    let s1 = sdSegment(p, tl, tr);
    let s2 = sdSegment(p, tr, vec2<f32>(-0.04, -h));
    return min(s1, s2);
  }
  // digit == 8
  let s1 = sdSegment(p, tl, tr);
  let s2 = sdSegment(p, tr, br);
  let s3 = sdSegment(p, br, bl);
  let s4 = sdSegment(p, bl, tl);
  let s5 = sdSegment(p, ml, mr);
  return min(min(s1, s2), min(min(s3, s4), s5));
}

// ---------------------------------------------------------------------------
// Analytical Ray-Primitive Intersections
// ---------------------------------------------------------------------------
fn intersectAABB(ro : vec3<f32>, invRd : vec3<f32>, bmin : vec3<f32>, bmax : vec3<f32>) -> vec2<f32> {
  let t0 = (bmin - ro) * invRd;
  let t1 = (bmax - ro) * invRd;
  let tmin = min(t0, t1);
  let tmax = max(t0, t1);
  let enter = max(max(tmin.x, tmin.y), tmin.z);
  let exit  = min(min(tmax.x, tmax.y), tmax.z);
  return vec2<f32>(enter, exit);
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

// Intersects a vertical cylinder centered at (cx, cz) spanning y in [y0, y1] with radius r
// Returns (tHit, isTopFace: 1.0 if top cap else 0.0)
fn intersectCylinderY(ro : vec3<f32>, rd : vec3<f32>, cx : f32, cz : f32, y0 : f32, y1 : f32, r : f32) -> vec2<f32> {
  var bestT : f32 = 1e9;
  var isTop : f32 = 0.0;

  // Top cap plane y = y1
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

  // Curved side wall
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

// Fast soft contact shadow on the wooden tabletop from nearby stations & belts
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
      let s = smoothstep(-0.02, 0.085, d);
      sh = min(sh, mix(0.42, 1.0, s));
    }
    let dAO = length(p.xz - nd.pos.xz) - r;
    if (dAO < 0.05) {
      sh = min(sh, mix(0.55, 1.0, smoothstep(-0.01, 0.05, dAO)));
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
    let a = ed.geom.xy;
    let b = ed.geom.zw;
    let dSeg = sdSegment(p.xz + shiftXZ * 0.4, a, b);
    let w = select(beltHalfW * 0.85, beltHalfW * 1.65, cnt == 2);
    if (dSeg < w + 0.04) {
      sh = min(sh, mix(0.62, 1.0, smoothstep(w * 0.6, w + 0.04, dSeg)));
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

  // Camera matching src/camera.ts exactly
  let camPos = vec3<f32>(0.0, 12.8, 2.15);
  let camTarget = vec3<f32>(0.0, 0.0, 0.08);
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
  let cWood     = toLinear(scene.pal[0].rgb);
  let cFrame    = toLinear(scene.pal[1].rgb);
  let cPlate    = toLinear(scene.pal[2].rgb);
  let cVermil   = toLinear(scene.pal[3].rgb);
  let cJade     = toLinear(scene.pal[4].rgb);
  let cBelt     = toLinear(scene.pal[5].rgb);
  let cGold     = toLinear(scene.pal[6].rgb);
  let cCrimson  = toLinear(scene.pal[7].rgb);

  let elapsed   = scene.h0.x;
  let cellSize  = scene.h0.w;
  let boardOffZ = scene.h1.y;
  let nodeCount = i32(scene.h1.z);
  let edgeCount = i32(scene.h1.w);
  let phase     = i32(scene.h2.y + 0.5);
  let sunDir    = normalize(scene.h3.xyz);
  let halfW     = scene.h7.x;
  let halfH     = scene.h7.y;

  // Hit record
  var bestT : f32 = 1e9;
  var hitN = vec3<f32>(0.0, 1.0, 0.0);
  var hitAlbedo = cFrame;
  var hitRough : f32 = 0.55;
  var hitMetal : f32 = 0.0;
  var hitEmissive = vec3<f32>(0.0);
  var hitKind : i32 = 0; // 0=table, 1=frame, 2=belt, 3=station, 4=sushi

  // -------------------------------------------------------------------------
  // 1. Base Hinoki Wood Counter & Smoked Walnut Frame Plane (y = 0.0)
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
        // Warm Hinoki cypress wood grain inside the 9x9 deck
        let grain = valueNoise(vec2<f32>(lp.x * 2.2, lp.y * 16.0)) * 0.55 +
                    sin(lp.y * 42.0 + valueNoise(lp * 3.5) * 4.0) * 0.08;
        var woodCol = cWood * (0.88 + 0.20 * grain);

        // Subtle recessed bamboo grid grooves aligning the 9x9 stations
        let gx = abs(fract((lp.x + halfW) / cellSize) - 0.5) * cellSize;
        let gz = abs(fract((lp.y + halfH) / cellSize) - 0.5) * cellSize;
        let cellEdgeX = abs(fract((lp.x + halfW) / cellSize + 0.5) - 0.5) * cellSize;
        let cellEdgeZ = abs(fract((lp.y + halfH) / cellSize + 0.5) - 0.5) * cellSize;
        let gridLine = smoothstep(0.004, 0.011, min(cellEdgeX, cellEdgeZ));
        woodCol = mix(cFrame * 0.55, woodCol, 0.72 + 0.28 * gridLine);

        // Soft recessed intersection dot at grid cell centers
        let centerDot = smoothstep(0.018, 0.032, length(vec2<f32>(gx, gz)));
        woodCol = mix(cWood * 0.78, woodCol, 0.55 + 0.45 * centerDot);

        // Inner bevel shadow near the walnut border frame
        let innerEdge = smoothstep(-0.10, 0.0, dBoard);
        woodCol *= mix(1.0, 0.68, innerEdge);

        hitAlbedo = woodCol;
        hitRough = 0.42;
        hitKind = 0;
      } else if (dFrame <= 0.0) {
        // Raised smoked walnut frame bezel (approximate height bump)
        let grain = valueNoise(vec2<f32>(lp.x * 12.0, lp.y * 12.0));
        hitAlbedo = cFrame * (0.90 + 0.22 * grain);
        // Thin inlaid brass trim line along frame center
        let trim = abs(dFrame + 0.065);
        if (trim < 0.011) {
          hitAlbedo = mix(cGold * 0.85, hitAlbedo, smoothstep(0.004, 0.011, trim));
          hitMetal = 0.65;
          hitRough = 0.25;
        } else {
          hitRough = 0.36;
        }
        hitKind = 1;
      } else {
        // Surrounding dark izakaya slate-walnut counter top with subtle woven tatami texture
        let weave = sin(p.x * 26.0) * sin(p.z * 26.0) * 0.05;
        let vig = clamp(1.0 - length(lp) * 0.085, 0.42, 1.0);
        hitAlbedo = cFrame * (0.48 + weave) * vig;
        hitRough = 0.62;
        hitKind = 0;
      }

      // Live rubber-band conveyor preview when dragging from a station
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

  // Board-volume bounding box early-out: skips 3D loops for >55% of portrait pixels outside the counter
  let boardVolHit = intersectAABB(
    ro,
    invRd,
    vec3<f32>(-halfW - 0.24, 0.0, boardOffZ - halfH - 0.24),
    vec3<f32>( halfW + 0.24, 0.24, boardOffZ + halfH + 0.24),
  );
  if (boardVolHit.x <= boardVolHit.y && boardVolHit.y > 0.0) {
  // -------------------------------------------------------------------------
  // 2. Raised 3D Walnut Counter Frame Rails (for true 3D depth)
  // -------------------------------------------------------------------------
  {
    let outerX = halfW + 0.19;
    let outerZ = halfH + 0.19;
    let innerX = halfW + 0.06;
    let innerZ = halfH + 0.06;
    let fh : f32 = 0.065;
    // 4 frame border bars: top, bottom, left, right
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
        hitRough = 0.34;
        hitMetal = 0.05;
        hitEmissive = vec3<f32>(0.0);
        // Brass corner accent pins
        let lp = abs(vec2<f32>(hp.x, hp.z - boardOffZ));
        if (lp.x > innerX + 0.01 && lp.y > innerZ + 0.01) {
          let pinD = length(lp - vec2<f32>(innerX + 0.065, innerZ + 0.065));
          if (pinD < 0.028) {
            hitAlbedo = cGold;
            hitMetal = 0.85;
            hitRough = 0.18;
          }
        }
        hitKind = 1;
      }
    }
  }

  // -------------------------------------------------------------------------
  // 3. 3D Stainless-Steel & Slatted Rubber Conveyor Belts (Single & Twin)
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
        let minX = min(p0.x, p1.x);
        let maxX = max(p0.x, p1.x);
        let cz = a.y + off;
        bmin = vec3<f32>(minX, 0.0, cz - laneHalfW);
        bmax = vec3<f32>(maxX, beltHeight, cz + laneHalfW);
      } else {
        let minZ = min(p0.y, p1.y);
        let maxZ = max(p0.y, p1.y);
        let cx = a.x + off;
        bmin = vec3<f32>(cx - laneHalfW, 0.0, minZ);
        bmax = vec3<f32>(cx + laneHalfW, beltHeight, maxZ);
      }

      let tBelt = intersectAABB(ro, invRd, bmin, bmax);
      if (tBelt.x > 0.0 && tBelt.x <= tBelt.y && tBelt.x < bestT) {
        bestT = tBelt.x;
        let hp = ro + rd * tBelt.x;
        hitN = boxNormal(hp, bmin, bmax);
        hitKind = 2;

        // Distance from lane centerline across width, and along travel axis
        var across : f32;
        var along : f32;
        if (isHoriz) {
          across = abs(hp.z - (a.y + off)) / laneHalfW;
          along = hp.x;
        } else {
          across = abs(hp.x - (a.x + off)) / laneHalfW;
          along = hp.z;
        }

        if (across > 0.74) {
          // Brushed stainless-steel outer conveyor guide rails
          hitAlbedo = toLinear(vec3<f32>(0.76, 0.79, 0.84));
          hitMetal = 0.85;
          hitRough = 0.22;
          hitEmissive = vec3<f32>(0.0);
        } else {
          // Animated dark charcoal slatted rubber conveyor track
          let slatPhase = fract(along * 16.0 - elapsed * beltSpeed * 3.8 * dirSign);
          let slatGroove = smoothstep(0.06, 0.16, slatPhase) * smoothstep(0.94, 0.84, slatPhase);
          var trackCol = cBelt * (0.62 + 0.52 * slatGroove);

          // Subtle directional chevron indicator down center of belt
          let chev = abs(fract((along - elapsed * beltSpeed * 0.24 * dirSign) * 5.0) - 0.5);
          if (across < 0.24 && chev < 0.08) {
            let accent = select(cGold * 0.55, cJade * 0.75, phase == 1);
            trackCol = mix(trackCol, accent, 0.45);
          }

          hitAlbedo = trackCol;
          hitMetal = 0.12;
          hitRough = 0.48;
          hitEmissive = vec3<f32>(0.0);
        }

        // Guardrail crossing blocker crimson pulse!
        if (flash > 0.01) {
          let pulse = 0.5 + 0.5 * sin(elapsed * 28.0);
          hitEmissive += cCrimson * clamp(flash * 1.4, 0.0, 1.0) * (0.55 + 0.45 * pulse);
        }
      }
    }
  }

  // -------------------------------------------------------------------------
  // 4. 3D Glazed Ceramic Sushi Stations (Dashed Capacity Ring + Countdown)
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

      hitKind = 3;
      hitEmissive = vec3<f32>(0.0);

      if (cylHit.y > 0.5) {
        // Top ceramic dish surface with subtle concave saucer normal!
        let rimSlope = smoothstep(0.55, 0.96, radN) * 0.22;
        let radialDir = normalize(vec2<f32>(localX, localZ) + vec2<f32>(1e-5, 0.0));
        hitN = normalize(vec3<f32>(-radialDir.x * rimSlope, 1.0, -radialDir.y * rimSlope));

        var col = cPlate;
        hitRough = 0.16;
        hitMetal = 0.04;

        // Subtle warm saucer shading in center well
        let wellShade = mix(0.95, 1.02, smoothstep(0.0, 0.62, radN));
        col *= wellShade;

        // Thin porcelain lip rim highlight
        if (radN > 0.91) {
          col = mix(col, cPlate * 0.80, smoothstep(0.91, 1.0, radN));
        }

        // --- OUTER SEGMENTED / DASHED CAPACITY RING (User's signature design!) ---
        if (radN >= 0.63 && radN <= 0.89) {
          // Angle starting from 12 o'clock (-Z is UP on screen), going clockwise (+X is right)
          let ang = atan2(localX, -localZ);
          let normAng = fract(ang / TWO_PI + 1.0); // [0, 1) clockwise from top
          let segF = normAng * f32(max(capCount, 1));
          let segIdx = i32(floor(segF));
          let segLocal = fract(segF);

          // Crisp angular dash gap between capacity segments
          let gapFrac = select(0.11, 0.15, capCount <= 2);
          let edgeFade = smoothstep(gapFrac * 0.45, gapFrac * 0.72, segLocal) *
                         smoothstep(1.0 - gapFrac * 0.45, 1.0 - gapFrac * 0.72, segLocal);
          let radialFade = smoothstep(0.63, 0.66, radN) * smoothstep(0.89, 0.86, radN);
          let segMask = edgeFade * radialFade;

          let isFilled = segIdx < connected;
          var segCol : vec3<f32>;
          if (isFilled) {
            segCol = select(cVermil, cJade, isSatisfied);
            if (isIsolated) {
              segCol = mix(cGold, cCrimson, 0.5 + 0.5 * sin(elapsed * 8.0));
            }
            hitEmissive += segCol * segMask * select(0.16, 0.28, isSatisfied);
          } else {
            // Unfilled recessed dark dash slot showing remaining capacity clearly
            segCol = toLinear(vec3<f32>(0.24, 0.21, 0.19));
          }
          col = mix(col, segCol, segMask);
          hitRough = mix(hitRough, select(0.45, 0.20, isFilled), segMask);
        }

        // --- CENTER COUNTDOWN NUMERAL (remaining) or CHECKMARK (0) ---
        // q.x = right (+X), q.y = up (-Z)
        let q = vec2<f32>(localX / (r * 0.64), -localZ / (r * 0.64));
        let dGlyph = sdDigit(q, remaining);
        let strokeW : f32 = 0.088;
        let glyphMask = 1.0 - smoothstep(strokeW - 0.025, strokeW + 0.025, dGlyph);
        if (glyphMask > 0.01) {
          var inkCol = toLinear(vec3<f32>(0.10, 0.09, 0.09)); // Deep crisp sumi-ink
          if (isSatisfied) {
            inkCol = cJade * 0.92;
            hitEmissive += cJade * glyphMask * 0.18;
          }
          if (isIsolated) {
            inkCol = cCrimson;
          }
          col = mix(col, inkCol, glyphMask);
          hitRough = mix(hitRough, 0.32, glyphMask);
        }

        // Selection brass-gold rim glow
        if (isSelected && radN > 0.87) {
          let rimGlow = smoothstep(0.87, 0.95, radN);
          col = mix(col, cGold, rimGlow * 0.9);
          hitEmissive += cGold * rimGlow * 0.55;
        } else if (isNeighbor && radN > 0.88) {
          // Subtle geometric orthogonal neighbor cue (zero spoiler)
          let cue = smoothstep(0.88, 0.96, radN);
          hitEmissive += cGold * cue * 0.25;
        }

        // Error guardrail crimson rim flash
        if (isError) {
          let rimErr = smoothstep(0.55, 0.95, radN);
          hitEmissive += cCrimson * rimErr * clamp(timer * 1.8, 0.0, 1.0) * 0.75;
        }

        // Victory shimmer
        if (phase == 1) {
          let wave = 0.5 + 0.5 * sin(elapsed * 4.5 - (cx + cz) * 1.4);
          hitEmissive += cJade * 0.08 * wave;
        }

        hitAlbedo = col;
      } else {
        // Vertical glazed porcelain / dark lacquer station base wall
        let sideN = normalize(vec3<f32>(localX, 0.15, localZ));
        hitN = sideN;
        let hFrac = (hp.y - y0) / max(y1 - y0, 1e-4);
        // Dark lacquer foot ring at bottom, glazed ceramic body above
        var wallCol = mix(cFrame * 0.85, cPlate * 0.86, smoothstep(0.22, 0.38, hFrac));
        if (isSelected) {
          wallCol = mix(wallCol, cGold, 0.45);
          hitEmissive += cGold * 0.25;
        } else if (isSatisfied) {
          wallCol = mix(wallCol, cJade, 0.22);
        }
        if (isError) {
          hitEmissive += cCrimson * clamp(timer * 1.6, 0.0, 1.0) * 0.55;
        }
        hitAlbedo = wallCol;
        hitRough = 0.22;
        hitMetal = 0.08;
      }
    }
  }

  // -------------------------------------------------------------------------
  // 5. 3D Gliding Miniature Sushi Pieces on Active Conveyor Belts!
  // -------------------------------------------------------------------------
  let sushiActive = i32(scene.h7.z + 0.5);
  if (sushiActive > 0) {
    for (var i : i32 = 0; i < 32; i = i + 1) {
      let s = scene.sushi[i];
      let sc = s.info.y;
      if (sc <= 0.01) {
        continue;
      }
      let pos = s.pos.xyz;
      let yaw = s.pos.w;
      let kind = i32(s.info.x + 0.5);
      let glow = s.info.z;

      // Bounding box oriented along horizontal (yaw~0) or vertical (yaw~PI/2) belt
      let alongH = select(0.048, 0.068, yaw < 0.7) * sc;
      let acrossH = select(0.068, 0.048, yaw < 0.7) * sc;
      let shH = 0.052 * sc;

      // Tiny miniature plate + sushi bounding AABB
      let bmin = vec3<f32>(pos.x - alongH, pos.y - 0.022, pos.z - acrossH);
      let bmax = vec3<f32>(pos.x + alongH, pos.y + shH, pos.z + acrossH);
      let tSushi = intersectAABB(ro, invRd, bmin, bmax);
      if (tSushi.x > 0.0 && tSushi.x <= tSushi.y && tSushi.x < bestT) {
        let hp = ro + rd * tSushi.x;
        let lp = (hp - pos) / max(sc, 0.1);
        // Rotate into sushi local axes (lx along belt, lz across belt)
        let lx = select(lp.z, lp.x, yaw < 0.7);
        let lz = select(-lp.x, lp.z, yaw < 0.7);

        // Soft rounded silhouette mask so sushi looks organic, not boxy
        let ellip = (lx / 0.066) * (lx / 0.066) + (lz / 0.046) * (lz / 0.046);
        if (ellip <= 1.05) {
          bestT = tSushi.x;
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
            // Miniature dark ceramic coaster dish under sushi
            hitAlbedo = toLinear(vec3<f32>(0.18, 0.20, 0.24));
            hitRough = 0.20;
          } else if (kind == 3) {
            // Maki roll (dark nori ring, white rice, coral/avocado center)
            let mr = length(vec2<f32>(lx, lz));
            if (mr > 0.036) {
              hitAlbedo = noriCol;
              hitRough = 0.65;
            } else if (mr > 0.018) {
              hitAlbedo = riceCol;
              hitRough = 0.52;
            } else {
              hitAlbedo = mix(salmonCol, avoCol, step(0.0, lx));
              hitRough = 0.24;
            }
          } else if (hp.y < pos.y + 0.022 * sc) {
            // Shari vinegared rice bed
            hitAlbedo = riceCol;
            hitRough = 0.55;
            if (abs(lx) < 0.013 && kind != 1) {
              hitAlbedo = noriCol;
            }
          } else {
            // Glossy fish/tamago topping
            if (kind == 0) {
              // Salmon nigiri with diagonal pale fat marbling
              let stripe = smoothstep(0.65, 0.92, sin((lx * 2.0 + lz * 1.2) * 95.0));
              hitAlbedo = mix(salmonCol, toLinear(vec3<f32>(1.0, 0.84, 0.74)), stripe * 0.42);
              hitRough = 0.14;
            } else if (kind == 1) {
              // Deep glossy ruby tuna maguro
              hitAlbedo = tunaCol;
              hitRough = 0.12;
            } else {
              // Golden tamago with crisp nori belt
              hitAlbedo = select(tamagoCol, noriCol, abs(lx) < 0.014);
              hitRough = select(0.28, 0.62, abs(lx) < 0.014);
            }
          }
          hitEmissive = hitAlbedo * glow * 0.30;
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

  // Soft cast shadow on tabletop & frame
  var shadow : f32 = 1.0;
  if (hitKind == 0 || hitKind == 1) {
    shadow = computeTableShadow(hitPos, sunDir, halfW, halfH, boardOffZ);
  }

  // Warm overhead Japanese lantern key light + cool skylight fill + warm table bounce
  let keyCol  = vec3<f32>(1.28, 1.18, 1.04);
  let fillCol = vec3<f32>(0.26, 0.30, 0.38);
  let bounce  = cWood * 0.16;

  // Cook-Torrance inspired Blinn-Phong specular with Schlick Fresnel
  let f0 = mix(vec3<f32>(0.04), hitAlbedo, hitMetal);
  let fresnel = f0 + (vec3<f32>(1.0) - f0) * pow(1.0 - NdotV, 5.0);
  let shininess = mix(110.0, 12.0, hitRough * hitRough);
  let specNorm = (shininess + 8.0) / (8.0 * PI);
  let spec = fresnel * pow(NdotH, shininess) * specNorm * NdotL * shadow;

  let diffWeight = (1.0 - hitMetal) * (1.0 - fresnel * 0.5);
  let direct = (hitAlbedo * diffWeight * NdotL * shadow + spec) * keyCol;
  let ambient = hitAlbedo * (fillCol * (0.55 + 0.45 * hitN.y) + bounce) * (0.45 + 0.55 * shadow);

  var color = direct + ambient + hitEmissive;

  // Subtle warm atmospheric vignette framing the portrait board
  let vig = 1.0 - dot(ndc * vec2<f32>(0.42, 0.30), ndc * vec2<f32>(0.42, 0.30));
  color *= clamp(vig, 0.72, 1.05);

  // ACES filmic tone map + single gamma encode (linear -> sRGB)
  color = acesToneMap(color);
  color = sqrt(clamp(color, vec3<f32>(0.0), vec3<f32>(1.0)));

  return vec4<f32>(color, 1.0);
}
