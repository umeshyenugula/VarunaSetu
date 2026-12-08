import { useEffect, useRef, useState } from 'react';
import type { TwinRun } from '../api/platformClient';

export type Sim3DMode = 'building' | 'rainwater' | 'accounting' | 'allocation' | 'credits' | 'city';

interface Sim3DCanvasProps {
  mode: Sim3DMode;
  run: TwinRun | null;
  selectedBuildingId: string;
  onSelectBuilding: (id: string) => void;
  rainfallMM: number;
  municipalFactor: number;
}

interface Vec3 { x: number; y: number; z: number }
interface Projected { x: number; y: number; depth: number }

/* ── palette: minimal white instrument ─────────────────────────────
   ink hairlines, white blocks, one electric water-blue accent. */
const INK = '#0a0a0a';
const ACCENT = '#0047e1';
const PAL = {
  buildingTop: '#ffffff', buildingLeft: '#e9e9e4', buildingRight: '#d8d8d2',
  accentTop: '#3d74ff', accentLeft: '#0047e1', accentRight: '#0035ad',
  washTop: 'rgba(0,71,225,0.16)', washLeft: 'rgba(0,71,225,0.10)', washRight: 'rgba(0,71,225,0.07)',
  accept: { top: '#1fae6e', left: '#00733c', right: '#005a2f' },
  escrow: { top: '#d8a03a', left: '#a26100', right: '#7d4a00' },
  quarantine: { top: '#e05252', left: '#c92121', right: '#a01818' },
  amber: { top: '#e8c542', left: '#a26100', right: '#7d4a00' },
};

function project(v: Vec3, yaw: number, pitch: number, zoom: number, cx: number, cy: number): Projected {
  const cosY = Math.cos(yaw), sinY = Math.sin(yaw);
  const cosP = Math.cos(pitch), sinP = Math.sin(pitch);
  const x1 = v.x * cosY - v.z * sinY;
  const z1 = v.x * sinY + v.z * cosY;
  const y2 = v.y * cosP + z1 * sinP;
  const z2 = -v.y * sinP + z1 * cosP;
  const dist = 560;
  const scale = (dist / Math.max(120, dist + z2)) * zoom;
  return { x: cx + x1 * scale, y: cy - y2 * scale, depth: z2 };
}

interface Face {
  pts: Projected[];
  fill: string;
  stroke?: string;
  depth: number;
}

function drawBox(
  faces: Face[],
  cx3: number, cy3: number, cz3: number,
  w: number, h: number, d: number,
  topCol: string, leftCol: string, rightCol: string,
  yaw: number, pitch: number, zoom: number, cx: number, cy: number,
  stroke = 'rgba(10,10,10,0.45)',
) {
  const hw = w / 2, hd = d / 2;
  const corners: Vec3[] = [
    { x: cx3 - hw, y: cy3, z: cz3 - hd },
    { x: cx3 + hw, y: cy3, z: cz3 - hd },
    { x: cx3 + hw, y: cy3, z: cz3 + hd },
    { x: cx3 - hw, y: cy3, z: cz3 + hd },
    { x: cx3 - hw, y: cy3 + h, z: cz3 - hd },
    { x: cx3 + hw, y: cy3 + h, z: cz3 - hd },
    { x: cx3 + hw, y: cy3 + h, z: cz3 + hd },
    { x: cx3 - hw, y: cy3 + h, z: cz3 + hd },
  ];
  const p = corners.map((c) => project(c, yaw, pitch, zoom, cx, cy));
  const quad = (idx: [number, number, number, number], fill: string) => {
    const pts = idx.map((i) => p[i]);
    const depth = pts.reduce((s, q) => s + q.depth, 0) / 4;
    faces.push({ pts, fill, stroke, depth });
  };
  quad([4, 5, 6, 7], topCol);
  quad([0, 1, 5, 4], leftCol);
  quad([1, 2, 6, 5], rightCol);
  quad([2, 3, 7, 6], leftCol);
  quad([3, 0, 4, 7], rightCol);
}

export default function Sim3DCanvas({
  mode, run, selectedBuildingId, onSelectBuilding, rainfallMM, municipalFactor,
}: Sim3DCanvasProps) {
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  const [yaw, setYaw] = useState(0.68);
  const [pitch, setPitch] = useState(0.46);
  const [zoom, setZoom] = useState(1.0);
  const [autoRotate, setAutoRotate] = useState(true);
  const dragRef = useRef<{ active: boolean; lx: number; ly: number }>({ active: false, lx: 0, ly: 0 });
  const hitBoxesRef = useRef<Array<{ id: string; x: number; y: number; r: number }>>([]);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    let ctx: CanvasRenderingContext2D | null = null;
    try {
      ctx = canvas.getContext('2d');
    } catch {
      return;
    }
    if (!ctx) return;

    let raf = 0;
    let t = 0;
    let curYaw = yaw;

    const drawLabel = (text: string, x: number, y: number) => {
      ctx!.font = '600 11px "JetBrains Mono", ui-monospace, monospace';
      const w = ctx!.measureText(text).width;
      ctx!.fillStyle = 'rgba(255,255,255,0.88)';
      ctx!.fillRect(x - 5, y - 11, w + 10, 16);
      ctx!.strokeStyle = 'rgba(10,10,10,0.35)';
      ctx!.lineWidth = 1;
      ctx!.strokeRect(x - 5, y - 11, w + 10, 16);
      ctx!.fillStyle = INK;
      ctx!.fillText(text, x, y);
    };

    const render = () => {
      t += 0.03;
      if (autoRotate && !dragRef.current.active) {
        curYaw += 0.0035;
      } else {
        curYaw = yaw;
      }

      const W = canvas.width;
      const H = canvas.height;
      const cx = W / 2;
      const cy = H * 0.56;

      // Pure white backdrop with a faint sky wash at the horizon
      ctx!.fillStyle = '#ffffff';
      ctx!.fillRect(0, 0, W, H);
      const grad = ctx!.createLinearGradient(0, 0, 0, H);
      grad.addColorStop(0, 'rgba(0,71,225,0.035)');
      grad.addColorStop(0.5, 'rgba(0,71,225,0)');
      ctx!.fillStyle = grad;
      ctx!.fillRect(0, 0, W, H);

      const faces: Face[] = [];
      const hitBoxes: Array<{ id: string; x: number; y: number; r: number }> = [];

      // Ground grid plane — ink hairlines on white
      for (let gx = -180; gx <= 180; gx += 60) {
        const a = project({ x: gx, y: 0, z: -180 }, curYaw, pitch, zoom, cx, cy);
        const b = project({ x: gx, y: 0, z: 180 }, curYaw, pitch, zoom, cx, cy);
        ctx!.strokeStyle = gx === 0 ? 'rgba(0,71,225,0.25)' : 'rgba(10,10,10,0.10)';
        ctx!.lineWidth = 1;
        ctx!.beginPath();
        ctx!.moveTo(a.x, a.y);
        ctx!.lineTo(b.x, b.y);
        ctx!.stroke();
      }
      for (let gz = -180; gz <= 180; gz += 60) {
        const a = project({ x: -180, y: 0, z: gz }, curYaw, pitch, zoom, cx, cy);
        const b = project({ x: 180, y: 0, z: gz }, curYaw, pitch, zoom, cx, cy);
        ctx!.strokeStyle = 'rgba(10,10,10,0.10)';
        ctx!.beginPath();
        ctx!.moveTo(a.x, a.y);
        ctx!.lineTo(b.x, b.y);
        ctx!.stroke();
      }

      const buildings = run?.buildings ?? [];
      const selB = buildings.find((b) => b.id === selectedBuildingId) ?? buildings[0];

      if (mode === 'building') {
        const cap = selB?.tank_capacity_l ?? 20000;
        const stor = selB?.storage_litres ?? 12000;
        const fillRatio = Math.max(0.05, Math.min(1, stor / Math.max(1, cap)));

        // Main Building Block — white block, ink edges
        drawBox(faces, 0, 0, 0, 96, 88, 76, PAL.buildingTop, PAL.buildingLeft, PAL.buildingRight, curYaw, pitch, zoom, cx, cy);
        // Rooftop Rainwater Catchment Pad — electric blue
        drawBox(faces, 0, 88, 0, 88, 5, 68, PAL.accentTop, PAL.accentLeft, PAL.accentRight, curYaw, pitch, zoom, cx, cy);
        // Overhead Tank on Roof — water level follows storage
        drawBox(faces, -22, 93, -12, 26, Math.max(4, 24 * fillRatio), 24, '#5c8bff', ACCENT, '#0035ad', curYaw, pitch, zoom, cx, cy);
        // Underground Sump (front-right cutaway)
        drawBox(faces, 82, 0, 26, 44, 34, 44, PAL.washTop, PAL.washLeft, PAL.washRight, curYaw, pitch, zoom, cx, cy, 'rgba(0,71,225,0.5)');
        drawBox(faces, 82, 1, 26, 40, Math.max(3, 30 * fillRatio), 40, PAL.accentTop, PAL.accentLeft, PAL.accentRight, curYaw, pitch, zoom, cx, cy);

        // 4 Water Sources around the building
        // 1. Municipal Inlet (left) — accent blue
        drawBox(faces, -95, 0, -25, 34, 24, 34, PAL.accentTop, PAL.accentLeft, PAL.accentRight, curYaw, pitch, zoom, cx, cy);
        // 2. Borewell Pump (back-left) — indigo
        drawBox(faces, -85, 0, 55, 28, 32, 28, '#6d7fdb', '#3b47b8', '#2c3592', curYaw, pitch, zoom, cx, cy);
        // 3. Tanker Bay / Truck (front-left) — amber
        drawBox(faces, -35, 0, 96, 52, 22, 24, PAL.amber.top, PAL.amber.left, PAL.amber.right, curYaw, pitch, zoom, cx, cy);
        // 4. RWH Recharge Pit (back-right) — green
        drawBox(faces, 88, 0, -56, 30, 14, 30, PAL.accept.top, PAL.accept.left, PAL.accept.right, curYaw, pitch, zoom, cx, cy);
      } else if (mode === 'accounting') {
        // 3D Water Accounting Balance & WIS 7-Pillar Visualization for selected building
        const acc = (selB as { last_account?: {
          opening_storage_litres?: number; municipal_inflow_litres?: number; borewell_inflow_litres?: number;
          tanker_inflow_litres?: number; rainwater_inflow_litres?: number; consumption_litres?: number;
          closing_storage_litres?: number; unexplained_diff_litres?: number;
        } })?.last_account;
        const bars: Array<{ x: number; z: number; val: number; top: string; left: string; right: string }> = [
          { x: -120, z: -40, val: acc?.opening_storage_litres ?? 10000, top: '#e9e9e4', left: '#c9c9c2', right: '#b3b3ab' },
          { x: -60, z: -40, val: (acc?.municipal_inflow_litres ?? 250) * 10, top: PAL.accentTop, left: PAL.accentLeft, right: PAL.accentRight },
          { x: 0, z: -40, val: (acc?.borewell_inflow_litres ?? 150) * 10, top: '#6d7fdb', left: '#3b47b8', right: '#2c3592' },
          { x: 60, z: -40, val: (acc?.tanker_inflow_litres ?? 500) * 4, top: PAL.amber.top, left: PAL.amber.left, right: PAL.amber.right },
          { x: 120, z: -40, val: (acc?.rainwater_inflow_litres ?? 1200) * 4, top: PAL.accept.top, left: PAL.accept.left, right: PAL.accept.right },
          { x: -60, z: 50, val: (acc?.consumption_litres ?? 400) * 10, top: '#e05252', left: '#c92121', right: '#a01818' },
          { x: 0, z: 50, val: acc?.closing_storage_litres ?? 11000, top: '#5c8bff', left: ACCENT, right: '#0035ad' },
          { x: 60, z: 50, val: Math.abs(acc?.unexplained_diff_litres ?? 0) * 10, top: '#e05252', left: '#c92121', right: '#a01818' },
        ];
        for (const b of bars) {
          const bh = Math.max(6, Math.min(115, (b.val / 20000) * 110));
          drawBox(faces, b.x, 0, b.z, 34, bh, 34, b.top, b.left, b.right, curYaw, pitch, zoom, cx, cy);
        }
      } else if (mode === 'credits') {
        // 3D Hash-Chained Water Credit Ledger Blocks + Building Credit Pillars
        const count = Math.max(buildings.length, 8);
        for (let i = 0; i < count; i++) {
          const b = buildings[i];
          const bx = ((i % 4) - 1.5) * 78;
          const bz = (Math.floor(i / 4) - 0.5) * 90 - 20;
          const wis = (b as { wis_score?: number })?.wis_score ?? 55;
          const bh = Math.max(12, (wis / 100) * 90);
          drawBox(faces, bx, 0, bz, 34, bh, 34, PAL.accept.top, PAL.accept.left, PAL.accept.right, curYaw, pitch, zoom, cx, cy);
        }
        // Chained Ledger Blocks along front axis
        const txBlocks = Math.min(6, Math.max(3, run?.step_count ?? 3));
        for (let k = 0; k < txBlocks; k++) {
          const lx = (k - (txBlocks - 1) / 2) * 56;
          drawBox(faces, lx, 0, 115, 32, 22, 24, PAL.amber.top, PAL.amber.left, PAL.amber.right, curYaw, pitch, zoom, cx, cy);
        }
      } else {
        // City / Rainwater Trust / Allocation 3D Fleet
        const count = Math.max(buildings.length, 12);
        const latestDecision = new Map<string, string>();
        for (const ev of run?.events ?? []) {
          latestDecision.set(ev.building_id, ev.decision);
        }

        for (let i = 0; i < count; i++) {
          const b = buildings[i];
          const col = i % 4;
          const row = Math.floor(i / 4);
          const bx = (col - 1.5) * 82;
          const bz = (row - 1.2) * 82;
          const cap = b?.tank_capacity_l ?? 20000;
          const stor = b?.storage_litres ?? (10000 + (i % 4) * 2500);
          const h = 28 + (cap / 35000) * 58;
          const fillH = Math.max(4, h * (stor / Math.max(1, cap)));
          const dec = b ? latestDecision.get(b.id) : 'ACCEPT';

          let topC: string = PAL.accentTop, leftC: string = PAL.accentLeft, rightC: string = PAL.accentRight;
          if (mode === 'rainwater') {
            if (dec === 'QUARANTINE') {
              topC = PAL.quarantine.top; leftC = PAL.quarantine.left; rightC = PAL.quarantine.right;
            } else if (dec === 'PROVISIONAL_ESCROW') {
              topC = PAL.escrow.top; leftC = PAL.escrow.left; rightC = PAL.escrow.right;
            } else {
              topC = PAL.accept.top; leftC = PAL.accept.left; rightC = PAL.accept.right;
            }
          } else if (mode === 'allocation') {
            const ratio = stor / Math.max(1, cap);
            if (ratio >= 0.6) {
              topC = PAL.accept.top; leftC = PAL.accept.left; rightC = PAL.accept.right; // surplus donor
            } else if (ratio <= 0.4) {
              topC = PAL.quarantine.top; leftC = PAL.quarantine.left; rightC = PAL.quarantine.right; // deficit receiver
            } else {
              topC = '#e9e9e4'; leftC = '#c9c9c2'; rightC = '#b3b3ab';
            }
          } else if (b && b.id === selB?.id) {
            topC = PAL.escrow.top; leftC = PAL.escrow.left; rightC = PAL.escrow.right;
          }

          drawBox(faces, bx, 0, bz, 38, h, 38, 'rgba(10,10,10,0.05)', 'rgba(10,10,10,0.09)', 'rgba(10,10,10,0.13)', curYaw, pitch, zoom, cx, cy, 'rgba(10,10,10,0.38)');
          drawBox(faces, bx, 1, bz, 32, fillH, 32, topC, leftC, rightC, curYaw, pitch, zoom, cx, cy);

          const pTop = project({ x: bx, y: h + 8, z: bz }, curYaw, pitch, zoom, cx, cy);
          if (b) {
            hitBoxes.push({ id: b.id, x: pTop.x, y: pTop.y, r: 22 * zoom });
          }
        }
      }

      // Painter's algorithm sort (far to near)
      faces.sort((a, b) => b.depth - a.depth);
      for (const f of faces) {
        ctx!.beginPath();
        ctx!.moveTo(f.pts[0].x, f.pts[0].y);
        for (let i = 1; i < f.pts.length; i++) ctx!.lineTo(f.pts[i].x, f.pts[i].y);
        ctx!.closePath();
        ctx!.fillStyle = f.fill;
        ctx!.fill();
        if (f.stroke) {
          ctx!.strokeStyle = f.stroke;
          ctx!.lineWidth = 1;
          ctx!.stroke();
        }
      }

      // Animated 3D Flow Particles (sources -> building or allocation arcs)
      if (mode === 'building') {
        const flow = (from: Vec3, to: Vec3, color: string, speed: number, active: boolean) => {
          if (!active) return;
          for (let k = 0; k < 4; k++) {
            const u = ((t * speed + k * 0.25) % 1);
            const pt = project({
              x: from.x + (to.x - from.x) * u,
              y: from.y + (to.y - from.y) * u + Math.sin(u * Math.PI) * 12,
              z: from.z + (to.z - from.z) * u,
            }, curYaw, pitch, zoom, cx, cy);
            ctx!.fillStyle = color;
            ctx!.beginPath();
            ctx!.arc(pt.x, pt.y, 4 * zoom, 0, Math.PI * 2);
            ctx!.fill();
          }
        };
        flow({ x: -95, y: 18, z: -25 }, { x: 0, y: 18, z: 0 }, ACCENT, 0.9, municipalFactor > 0.05);
        flow({ x: -85, y: 24, z: 55 }, { x: 0, y: 20, z: 0 }, '#3b47b8', 0.7, true);
        flow({ x: -35, y: 16, z: 96 }, { x: 82, y: 20, z: 26 }, '#a26100', 0.8, true);
        flow({ x: 0, y: 90, z: 0 }, { x: 82, y: 26, z: 26 }, '#00733c', 1.1, rainfallMM > 0.5);
      } else if (mode === 'allocation') {
        // Animated 3D Tanker & Rainwater Bank transfer arcs between surplus and deficit buildings
        const bList = run?.buildings ?? [];
        const bPos = new Map<string, Vec3>();
        bList.forEach((b, i) => {
          bPos.set(b.id, { x: ((i % 4) - 1.5) * 82, y: 55, z: (Math.floor(i / 4) - 1.2) * 82 });
        });
        const items = (run as { last_allocation_plan?: { items?: Array<{ supply_node_id: string; demand_node_id: string }> } })?.last_allocation_plan?.items ?? [];
        for (const it of items.slice(0, 6)) {
          const from = bPos.get(it.supply_node_id);
          const to = bPos.get(it.demand_node_id);
          if (!from || !to) continue;
          for (let k = 0; k < 4; k++) {
            const u = (t * 0.65 + k * 0.25) % 1;
            const pt = project({
              x: from.x + (to.x - from.x) * u,
              y: from.y + Math.sin(u * Math.PI) * 42,
              z: from.z + (to.z - from.z) * u,
            }, curYaw, pitch, zoom, cx, cy);
            ctx!.fillStyle = ACCENT;
            ctx!.beginPath();
            ctx!.arc(pt.x, pt.y, 4 * zoom, 0, Math.PI * 2);
            ctx!.fill();
          }
        }
      } else if (mode === 'credits') {
        // Animated hash-chain links between credit blocks
        const txBlocks = Math.min(6, Math.max(3, run?.step_count ?? 3));
        for (let k = 0; k < txBlocks - 1; k++) {
          const pA = project({ x: (k - (txBlocks - 1) / 2) * 56 + 16, y: 12, z: 115 }, curYaw, pitch, zoom, cx, cy);
          const pB = project({ x: (k + 1 - (txBlocks - 1) / 2) * 56 - 16, y: 12, z: 115 }, curYaw, pitch, zoom, cx, cy);
          ctx!.strokeStyle = '#a26100';
          ctx!.lineWidth = 2;
          ctx!.setLineDash([5, 3]);
          ctx!.beginPath();
          ctx!.moveTo(pA.x, pA.y);
          ctx!.lineTo(pB.x, pB.y);
          ctx!.stroke();
          ctx!.setLineDash([]);
        }
      }

      // Animated 3D Rain Particles when rainfall > 0
      if (rainfallMM > 0.5) {
        ctx!.strokeStyle = 'rgba(0,71,225,0.55)';
        ctx!.lineWidth = 1.5;
        const drops = Math.min(45, Math.round(rainfallMM * 1.5) + 10);
        for (let d = 0; d < drops; d++) {
          const rx = ((d * 73) % 300) - 150;
          const rz = ((d * 137) % 300) - 150;
          const ry = 160 - (((t * 140 + d * 29) % 150));
          const p1 = project({ x: rx, y: ry, z: rz }, curYaw, pitch, zoom, cx, cy);
          const p2 = project({ x: rx, y: ry - 14, z: rz }, curYaw, pitch, zoom, cx, cy);
          ctx!.beginPath();
          ctx!.moveTo(p1.x, p1.y);
          ctx!.lineTo(p2.x, p2.y);
          ctx!.stroke();
        }
      }

      // Floating labels for selected building / sources — ink chips on white
      if (mode === 'building') {
        const labels: Array<[Vec3, string]> = [
          [{ x: -95, y: 34, z: -25 }, 'Municipal'],
          [{ x: -85, y: 42, z: 55 }, 'Borewell'],
          [{ x: -35, y: 32, z: 96 }, 'Tanker Bay'],
          [{ x: 82, y: 44, z: 26 }, 'UG Sump'],
          [{ x: -22, y: 126, z: -12 }, 'OH Tank'],
          [{ x: 88, y: 24, z: -56 }, 'Recharge Pit'],
        ];
        for (const [v, text] of labels) {
          const p = project(v, curYaw, pitch, zoom, cx, cy);
          drawLabel(text, p.x - 24, p.y);
        }
      } else if (mode === 'accounting') {
        const labels: Array<[Vec3, string]> = [
          [{ x: -120, y: 70, z: -40 }, 'Opening'],
          [{ x: -60, y: 70, z: -40 }, 'Municipal'],
          [{ x: 0, y: 70, z: -40 }, 'Borewell'],
          [{ x: 60, y: 70, z: -40 }, 'Tanker'],
          [{ x: 120, y: 70, z: -40 }, 'Rainwater'],
          [{ x: -60, y: 70, z: 50 }, 'Consumed'],
          [{ x: 0, y: 70, z: 50 }, 'Closing'],
          [{ x: 60, y: 70, z: 50 }, 'Diff D'],
        ];
        for (const [v, text] of labels) {
          const p = project(v, curYaw, pitch, zoom, cx, cy);
          drawLabel(text, p.x - 22, p.y);
        }
      } else if (mode === 'credits') {
        const p = project({ x: 0, y: 36, z: 115 }, curYaw, pitch, zoom, cx, cy);
        drawLabel('Hash-Chained Credit Ledger', p.x - 75, p.y);
      }

      hitBoxesRef.current = hitBoxes;
      raf = requestAnimationFrame(render);
    };

    raf = requestAnimationFrame(render);
    return () => cancelAnimationFrame(raf);
  }, [mode, run, selectedBuildingId, yaw, pitch, zoom, autoRotate, rainfallMM, municipalFactor]);

  const selB = (run?.buildings ?? []).find((b) => b.id === selectedBuildingId) ?? run?.buildings?.[0];

  return (
    <div style={{ position: 'relative', overflow: 'hidden', border: '1px solid var(--line-strong)', background: '#fff' }}>
      <canvas
        ref={canvasRef}
        width={820}
        height={400}
        style={{ width: '100%', height: 'auto', display: 'block', cursor: 'grab' }}
        onMouseDown={(e) => {
          dragRef.current = { active: true, lx: e.clientX, ly: e.clientY };
          setAutoRotate(false);
        }}
        onMouseMove={(e) => {
          if (!dragRef.current.active) return;
          const dx = e.clientX - dragRef.current.lx;
          const dy = e.clientY - dragRef.current.ly;
          dragRef.current = { active: true, lx: e.clientX, ly: e.clientY };
          setYaw((y) => y + dx * 0.008);
          setPitch((p) => Math.max(0.15, Math.min(1.2, p + dy * 0.006)));
        }}
        onMouseUp={() => { dragRef.current.active = false; }}
        onMouseLeave={() => { dragRef.current.active = false; }}
        onClick={(e) => {
          const rect = e.currentTarget.getBoundingClientRect();
          const sx = ((e.clientX - rect.left) / rect.width) * e.currentTarget.width;
          const sy = ((e.clientY - rect.top) / rect.height) * e.currentTarget.height;
          for (const hb of hitBoxesRef.current) {
            if (Math.hypot(sx - hb.x, sy - hb.y) <= hb.r) {
              onSelectBuilding(hb.id);
              break;
            }
          }
        }}
      />
      {/* instrument HUD */}
      <div className="hud" style={{ top: 10, left: 10 }}>
        <h4>Mode · {mode}</h4>
        <div className="hud-row"><span>Buildings</span><b>{run?.buildings?.length ?? 0}</b></div>
        <div className="hud-row"><span>Sim clock</span><b>{run ? new Date(run.sim_clock_current).toISOString().slice(11, 16) : '—'}</b></div>
        <div className="hud-row"><span>Step</span><b>{run ? `${run.step_count}/${run.max_steps}` : '—'}</b></div>
        <div className="hud-row"><span>Rain</span><b>{rainfallMM} mm</b></div>
        <div className="hud-row"><span>Muni factor</span><b>{municipalFactor.toFixed(2)}</b></div>
      </div>
      {selB && (
        <div className="hud" style={{ bottom: 10, right: 10 }}>
          <h4>Selected · {selB.name}</h4>
          <div className="hud-row"><span>Storage</span><b>{Math.round(selB.storage_litres).toLocaleString()} L</b></div>
          <div className="hud-row"><span>Fill</span><b>{Math.round((selB.storage_litres / Math.max(1, selB.tank_capacity_l)) * 100)}%</b></div>
          <div className="hud-row"><span>Sensor</span><b>{selB.sensor_health}</b></div>
        </div>
      )}
      <div style={{ position: 'absolute', top: 10, right: 10, display: 'flex', gap: '0.35rem' }}>
        <button type="button" className="btn" onClick={() => setZoom((z) => Math.min(1.8, z + 0.15))}>+</button>
        <button type="button" className="btn" onClick={() => setZoom((z) => Math.max(0.6, z - 0.15))}>−</button>
        <button type="button" className="btn" onClick={() => setAutoRotate((a) => !a)}>{autoRotate ? 'Pause orbit' : 'Auto orbit'}</button>
        <button type="button" className="btn" onClick={() => { setYaw(0.68); setPitch(0.46); setZoom(1.0); setAutoRotate(true); }}>Reset 3D</button>
      </div>
      <div style={{ position: 'absolute', bottom: 10, left: 12, color: 'var(--muted)', fontSize: '0.78rem', background: 'rgba(255,255,255,0.9)', border: '1px solid var(--line)', padding: '4px 8px' }}>
        Drag to orbit 3D · Click building to inspect · Mode: <strong>{mode.toUpperCase()}</strong>
      </div>
    </div>
  );
}
