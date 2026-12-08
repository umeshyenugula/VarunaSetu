import { useEffect, useMemo, useState } from 'react';
import { cellToBoundary, cellToLatLng, gridDisk, gridDiskDistances, latLngToCell } from 'h3-js';
import { getAnalytics } from '../api/client';
import Wordmark from '../brand/Wordmark';
import { docsUrl, simulatorUrl } from '../config';
import type { AnalyticsSummary } from '../types';
import { NAV, type NavRoute } from '../routes';
import { buildHash } from '../router';

/* ── The hero is the virtual city itself: a real, contiguous H3 flower ──
   Same centre (HITEC City, Hyderabad) and resolution as the backend's
   citysim.World, projected to SVG. Every hexagon shares real edges. */
const CITY = { lat: 17.4435, lng: 78.3772, res: 9 };

function HexFlower() {
  const { cells, viewBox } = useMemo(() => {
    const centre = latLngToCell(CITY.lat, CITY.lng, CITY.res);
    const rings = gridDiskDistances(centre, 2); // 1 + 6 + 12 = 19 edge-adjacent cells
    const [lat0, lng0] = cellToLatLng(centre);
    const k = Math.cos((CITY.lat * Math.PI) / 180);
    const toXY = (lat: number, lng: number) => [(lng - lng0) * k * 111320, (lat - lat0) * 110540] as const;
    const flat = rings.flatMap((ring, r) =>
      ring.map((id) => {
        const pts = cellToBoundary(id).map(([la, lo]) => toXY(la, lo));
        return { id, ring: r, pts };
      }),
    );
    const xs = flat.flatMap((c) => c.pts.map((p) => p[0]));
    const ys = flat.flatMap((c) => c.pts.map((p) => p[1]));
    const pad = 40;
    const minX = Math.min(...xs) - pad, maxX = Math.max(...xs) + pad;
    const minY = Math.min(...ys) - pad, maxY = Math.max(...ys) + pad;
    return {
      cells: flat,
      viewBox: `${minX} ${-maxY} ${maxX - minX} ${maxY - minY}`,
    };
  }, []);

  return (
    <svg className="hex-flower" viewBox={viewBox} aria-label="The VarunaSetu virtual city: 19 contiguous H3 cells around HITEC City, Hyderabad" role="img">
      {cells.map((c, i) => (
        <polygon
          key={c.id}
          className={`hx r${c.ring}`}
          points={c.pts.map(([x, y]) => `${x.toFixed(1)},${(-y).toFixed(1)}`).join(' ')}
          style={{ animationDelay: `${c.ring * 180 + i * 28}ms` }}
        />
      ))}
    </svg>
  );
}

/* Live numbers for the stat strip; falls back to placeholders when the backend is down. */
function useLandingStats() {
  const [a, setA] = useState<AnalyticsSummary | null>(null);
  useEffect(() => {
    let on = true;
    getAnalytics().then((v) => on && setA(v)).catch(() => undefined);
    return () => { on = false; };
  }, []);
  return a;
}

export default function Landing() {
  const analytics = useLandingStats();
  const acceptedShare = analytics && analytics.totalReadings ? Math.round((analytics.accepted / analytics.totalReadings) * 100) : null;

  return (
    <div className="landing">
      <section className="landing-hero">
        <div className="lh-copy">
          <div className="lh-kicker"><span className="k-idx">H3</span><span className="k-sep">/</span><span>RES 9 · HYDERABAD</span><span className="k-sep">/</span><span>VARUNASETU</span></div>
          <h1>Every drop,<br />proven.</h1>
          <p className="lh-lede">
            Rooftop rainwater telemetry that is authenticated, physically bounded, cross-checked against its
            H3 neighbourhood and written to a tamper-evident ledger — before it can earn a single water credit.
          </p>
          <div className="lh-actions">
            <a className="btn primary" href={buildHash(['story'])}>Run the story simulation →</a>
            <a className="btn" href={buildHash(['map'])}>Open the H3 map</a>
            <a className="btn" href={docsUrl()} target="_blank" rel="noopener noreferrer">Documentation ↗</a>
          </div>
        </div>
        <div className="lh-figure" aria-hidden="true"><HexFlower /></div>
      </section>

      <section className="stat-strip" aria-label="Live platform status">
        {[
          { k: 'Telemetry readings', v: analytics ? analytics.totalReadings.toLocaleString() : '—' },
          { k: 'Accepted first-pass', v: acceptedShare == null ? '—' : `${acceptedShare}%` },
          { k: 'Escrow resolution rate', v: analytics?.escrowResolutionRate == null ? '—' : `${Math.round(analytics.escrowResolutionRate * 100)}%` },
          { k: 'Enrolled devices', v: analytics ? analytics.activeDevices : '—' },
          { k: 'H3 cells in the city', v: gridDisk(latLngToCell(CITY.lat, CITY.lng, CITY.res), 2).length },
        ].map((s, i) => (
          <div key={s.k} style={{ animationDelay: `${i * 70}ms` }}>
            <div className="ss-label">{s.k}</div>
            <div className="ss-value">{s.v}</div>
          </div>
        ))}
      </section>

      <section className="landing-directory" aria-label="All screens">
        <div className="ld-head">
          <h2>The instrument panel</h2>
          <p>Fifteen screens, numbered like an instrument rack. Everything is one click deep.</p>
        </div>
        <div className="ld-grid">
          {/* Balanced two-column rack; the five-row Monitoring group closes it as a full-width band. */}
          {['Simulation', 'Building Ops', 'Rainwater Bank', 'City & Twin', 'Monitoring'].map((group, gi) => (
            <div className={`ld-group${group === 'Monitoring' ? ' ld-wide' : ''}`} key={group} style={{ animationDelay: `${gi * 70}ms` }}>
              <div className="ld-group-title">{group}</div>
              <ul>
                {NAV.filter((r: NavRoute) => r.group === group).map((r) => (
                  <li key={r.id}>
                    <a href={buildHash([r.id])}>
                      <span className="nav-idx">{r.index}</span>
                      <span className="ld-label">{r.label}</span>
                      <span className="ld-desc">{r.description}</span>
                      <span className="ld-arrow" aria-hidden="true">→</span>
                    </a>
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </div>
      </section>

      <footer className="landing-foot">
        <div className="lf-brand"><Wordmark className="wordmark" /><span>Urban water verification · research prototype, not production-ready</span></div>
        <div className="lf-links">
          <a href={docsUrl()} target="_blank" rel="noopener noreferrer">Documentation ↗</a>
          <a href={simulatorUrl()} target="_blank" rel="noopener noreferrer">City simulator ↗</a>
          <a href={`http://localhost:8091/?dashboard=${encodeURIComponent(window.location.origin)}`} target="_blank" rel="noopener noreferrer">3D studio ↗</a>
          <a href="https://github.com/umeshyenugula/VarunaSetu" target="_blank" rel="noopener noreferrer">GitHub ↗</a>
        </div>
      </footer>
    </div>
  );
}
