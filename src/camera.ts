// Exact aspect-aware pinhole camera math matching src/renderer/raytrace.wgsl
export const CAM_TARGET = [0.0, 0.0, 0.06] as const;
export const CAM_FOV_Y = 0.72;

export function getCameraPos(aspect: number): [number, number, number] {
  // Portrait iPhone 16 (aspect ~0.46) -> (0, 12.8, 2.15)
  // Wide PC Desktop (aspect >= 1.34) -> (0, 7.35, 1.32) so board fills ~76% of desktop height
  const tLand = Math.max(0, Math.min(1, (aspect - 0.62) / 0.72));
  const y = 12.8 + (7.35 - 12.8) * tLand;
  const z = 2.15 + (1.32 - 2.15) * tLand;
  return [0.0, y, z];
}

interface Basis {
  camX: number;
  camY: number;
  camZ: number;
  fx: number;
  fy: number;
  fz: number;
  rx: number;
  ry: number;
  rz: number;
  ux: number;
  uy: number;
  uz: number;
  tanHalfFov: number;
}

function getCameraBasis(aspect: number): Basis {
  const [camX, camY, camZ] = getCameraPos(aspect);
  const dx = CAM_TARGET[0] - camX;
  const dy = CAM_TARGET[1] - camY;
  const dz = CAM_TARGET[2] - camZ;
  const fLen = Math.hypot(dx, dy, dz);
  const fx = dx / fLen;
  const fy = dy / fLen;
  const fz = dz / fLen;

  const rLen = Math.hypot(-fz, fx);
  const rx = -fz / rLen;
  const ry = 0;
  const rz = fx / rLen;

  const ux = ry * fz - rz * fy;
  const uy = rz * fx - rx * fz;
  const uz = rx * fy - ry * fx;

  return {
    camX,
    camY,
    camZ,
    fx,
    fy,
    fz,
    rx,
    ry,
    rz,
    ux,
    uy,
    uz,
    tanHalfFov: Math.tan(CAM_FOV_Y * 0.5),
  };
}

/**
 * Unprojects a normalized viewport coordinate (u, v in [0, 1], top-left origin)
 * onto the horizontal plane y = planeY in world space.
 */
export function unprojectScreenToPlane(
  u: number,
  v: number,
  aspect: number,
  planeY = 0.0,
): { wx: number; wz: number } | null {
  const b = getCameraBasis(aspect);
  const ndcX = u * 2 - 1;
  const ndcY = 1 - v * 2;

  const rdx = b.fx + b.rx * (ndcX * aspect * b.tanHalfFov) + b.ux * (ndcY * b.tanHalfFov);
  const rdy = b.fy + b.ry * (ndcX * aspect * b.tanHalfFov) + b.uy * (ndcY * b.tanHalfFov);
  const rdz = b.fz + b.rz * (ndcX * aspect * b.tanHalfFov) + b.uz * (ndcY * b.tanHalfFov);

  if (Math.abs(rdy) < 1e-5) return null;
  const t = (planeY - b.camY) / rdy;
  if (t <= 0) return null;

  return {
    wx: b.camX + rdx * t,
    wz: b.camZ + rdz * t,
  };
}

/**
 * Projects a world-space point (wx, wy, wz) to normalized viewport coordinates
 * (screenX, screenY in [0, 1], top-left origin) for exact E2E touch & mouse gestures.
 */
export function projectWorldToScreen(
  wx: number,
  wy: number,
  wz: number,
  aspect: number,
): { screenX: number; screenY: number } {
  const b = getCameraBasis(aspect);
  const vx = wx - b.camX;
  const vy = wy - b.camY;
  const vz = wz - b.camZ;

  const zDepth = vx * b.fx + vy * b.fy + vz * b.fz;
  const xProj = vx * b.rx + vy * b.ry + vz * b.rz;
  const yProj = vx * b.ux + vy * b.uy + vz * b.uz;

  const ndcX = xProj / (zDepth * aspect * b.tanHalfFov);
  const ndcY = yProj / (zDepth * b.tanHalfFov);

  return {
    screenX: (ndcX + 1) * 0.5,
    screenY: (1 - ndcY) * 0.5,
  };
}
