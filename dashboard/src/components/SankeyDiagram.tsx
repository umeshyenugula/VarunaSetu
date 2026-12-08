import { useState } from 'react';

interface SankeyProps {
  data: {
    rainfall_potential_l: number;
    rooftop_runoff_l: number;
    collected_rwh_l: number;
    municipal_l: number;
    borewell_l: number;
    tanker_l: number;
    storage_l: number;
    consumption_l: number;
    unaccounted_l: number;
  };
  dataClass: string;
}

export default function SankeyDiagram({ data, dataClass }: SankeyProps) {
  const [hover, setHover] = useState<string | null>(null);
  if (!data) return null;
  const totalIn = Math.max(1, (data.collected_rwh_l ?? 0) + (data.municipal_l ?? 0) + (data.borewell_l ?? 0) + (data.tanker_l ?? 0));
  const wScale = (v: number) => Math.max(4, Math.min(54, (v / totalIn) * 110));

  const nodes = [
    { x: 20, y: 24, h: 42, label: 'Rainfall Potential', val: data.rainfall_potential_l, col: '#0ea5e9' },
    { x: 185, y: 24, h: 40, label: 'Rooftop Runoff', val: data.rooftop_runoff_l, col: '#38bdf8' },
    { x: 345, y: 24, h: 36, label: 'RWH Collected', val: data.collected_rwh_l, col: '#10b981' },
    { x: 345, y: 80, h: 28, label: 'Municipal', val: data.municipal_l, col: '#3b82f6' },
    { x: 345, y: 124, h: 24, label: 'Borewell', val: data.borewell_l, col: '#6366f1' },
    { x: 345, y: 164, h: 22, label: 'Tanker', val: data.tanker_l, col: '#f59e0b' },
    { x: 525, y: 58, h: 96, label: 'Building Storage', val: data.storage_l, col: '#0284c7' },
    { x: 705, y: 36, h: 64, label: 'Consumption', val: data.consumption_l, col: '#ec4899' },
    { x: 705, y: 124, h: 38, label: 'Unaccounted / Loss', val: data.unaccounted_l, col: '#ef4444' },
  ];

  const links = [
    { x1: 125, y1: 45, x2: 185, y2: 44, w: wScale(data.rainfall_potential_l * 0.4), col: 'rgba(14,165,233,0.35)', tip: `Rainfall Potential → Runoff: ${Math.round(data.rooftop_runoff_l).toLocaleString()} L` },
    { x1: 290, y1: 44, x2: 345, y2: 42, w: wScale(data.collected_rwh_l), col: 'rgba(16,185,129,0.45)', tip: `Runoff → RWH Collected: ${Math.round(data.collected_rwh_l).toLocaleString()} L` },
    { x1: 450, y1: 42, x2: 525, y2: 74, w: wScale(data.collected_rwh_l), col: 'rgba(16,185,129,0.45)', tip: `RWH → Storage: ${Math.round(data.collected_rwh_l).toLocaleString()} L` },
    { x1: 450, y1: 94, x2: 525, y2: 96, w: wScale(data.municipal_l), col: 'rgba(59,130,246,0.4)', tip: `Municipal → Storage: ${Math.round(data.municipal_l).toLocaleString()} L` },
    { x1: 450, y1: 136, x2: 525, y2: 118, w: wScale(data.borewell_l), col: 'rgba(99,102,241,0.4)', tip: `Borewell → Storage: ${Math.round(data.borewell_l).toLocaleString()} L` },
    { x1: 450, y1: 175, x2: 525, y2: 138, w: wScale(data.tanker_l), col: 'rgba(245,158,11,0.4)', tip: `Tanker → Storage: ${Math.round(data.tanker_l).toLocaleString()} L` },
    { x1: 630, y1: 92, x2: 705, y2: 68, w: wScale(data.consumption_l), col: 'rgba(236,72,153,0.4)', tip: `Storage → Consumption: ${Math.round(data.consumption_l).toLocaleString()} L` },
    { x1: 630, y1: 130, x2: 705, y2: 143, w: wScale(data.unaccounted_l), col: 'rgba(239,68,68,0.4)', tip: `Storage → Unaccounted/Loss: ${Math.round(data.unaccounted_l).toLocaleString()} L` },
  ];

  return (
    <div style={{ display: 'grid', gap: '0.5rem' }}>
      <div style={{ fontSize: '0.82rem', color: '#64748b' }}>
        Data classification: <strong>{dataClass}</strong> · {hover ?? 'Hover over any flow band to inspect exact volume (L).'}
      </div>
      <svg viewBox="0 0 840 215" style={{ width: '100%', height: 'auto', border: '1px solid #e2e8f0', background: '#f8fafc' }} role="img" aria-label="Water Balance Sankey Diagram">
        {links.map((l, i) => {
          const mx = (l.x1 + l.x2) / 2;
          const d = `M ${l.x1} ${l.y1} C ${mx} ${l.y1}, ${mx} ${l.y2}, ${l.x2} ${l.y2}`;
          return (
            <path key={i} d={d} fill="none" stroke={l.col} strokeWidth={l.w} onMouseEnter={() => setHover(l.tip)} onMouseLeave={() => setHover(null)} style={{ cursor: 'pointer' }} />
          );
        })}
        {nodes.map((n, i) => (
          <g key={i} onMouseEnter={() => setHover(`${n.label}: ${Math.round(n.val).toLocaleString()} L`)} onMouseLeave={() => setHover(null)}>
            <rect x={n.x} y={n.y} width={105} height={n.h} fill={n.col} rx={2} />
            <text x={n.x + 6} y={n.y + 15} fill="#fff" fontSize="10.5" fontWeight="600">{n.label}</text>
            <text x={n.x + 6} y={n.y + 29} fill="#f1f5f9" fontSize="10">{Math.round(n.val).toLocaleString()} L</text>
          </g>
        ))}
      </svg>
    </div>
  );
}
