import { useEffect, useState } from 'react';
import { platformApi, type CityOverview } from '../api/platformClient';
import { Banner, Button, Card, Empty, Metric, TableWrap } from '../ui';

const LAYERS = [
  'Buildings & H3 Cells',
  'Rainfall Distribution',
  'Collection Density (RWH)',
  'Tank Storage & Risk',
  'Groundwater Dependency',
  'Water Demand',
  'Anomalies & Residuals',
  'Flood Risk',
  'Allocation Routes',
  'v2 Reachability Tubes & Sheaf Cuts',
] as const;

export default function GeospatialAnalytics() {
  const [layer, setLayer] = useState<string>(LAYERS[0]);
  const [overview, setOverview] = useState<CityOverview | null>(null);
  const [v2Overlay, setV2Overlay] = useState<Awaited<ReturnType<typeof platformApi.runV2Verify>> | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function load() {
    setError(null);
    try {
      const [cRes, vRes] = await Promise.all([
        platformApi.cityIntelligence(9),
        platformApi.runV2Verify(24.5, 35.0, 110.0).catch(() => null),
      ]);
      setOverview(cRes);
      setV2Overlay(vRes);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load geospatial analytics');
    }
  }

  useEffect(() => { void load(); }, []);

  return (
    <div style={{ display: 'grid', gap: '1.25rem' }}>
      {error && <Banner tone="error">{error}</Banner>}
      <Banner tone="info">{overview?.coverage_limitation ?? 'PostGIS & H3 geospatial aggregation across participating buildings.'}</Banner>
      <Card
        title="Geospatial Layer Explorer"
        note="Select an operational layer to inspect H3 cell-level distribution and drill down into participating cells."
        actions={
          <div style={{ display: 'flex', gap: '0.5rem', flexWrap: 'wrap' }}>
            <select value={layer} onChange={(e) => setLayer(e.target.value)} aria-label="Geospatial layer">
              {LAYERS.map((l) => <option key={l} value={l}>{l}</option>)}
            </select>
            <Button onClick={() => void load()}>Refresh</Button>
          </div>
        }
      >
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(150px, 1fr))', gap: '1rem', marginBottom: '1rem' }}>
          <Metric label="Active Layer" value={layer.split(' ')[0]} />
          <Metric label="H3 Cells" value={overview?.cells?.length ?? 0} />
          <Metric label="Reporting Buildings" value={overview?.reporting_buildings ?? 0} />
          <Metric label="Completeness" value={`${Math.round((overview?.data_completeness ?? 0) * 100)}%`} />
        </div>
        {!overview || (overview.cells ?? []).length === 0 ? (
          <Empty>No H3 cells populated yet. Seed 100 demo buildings or ingest building telemetry first.</Empty>
        ) : (
          <TableWrap>
            <table>
              <thead><tr><th>H3 Cell</th><th>Buildings</th><th>Completeness</th><th>RWH Share</th><th>GW Share</th><th>Storage Risk</th><th>Diff (L)</th></tr></thead>
              <tbody>
                {overview.cells.map((c) => (
                  <tr key={c.h3_index}>
                    <td><code>{c.h3_index}</code></td>
                    <td>{c.reporting_buildings}/{c.registered_buildings}</td>
                    <td>{Math.round(c.data_completeness * 100)}%</td>
                    <td>{Math.round(c.rainwater_share * 100)}%</td>
                    <td>{Math.round(c.borewell_share * 100)}%</td>
                    <td>{c.storage_risk_score.toFixed(2)}</td>
                    <td>{c.unexplained_diff_litres.toFixed(1)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </TableWrap>
        )}
      </Card>

      {v2Overlay?.sheaf_coboundary && (
        <Card title="Plane B Spatial Overlays · Reachability Tubes, Sheaf Cuts & Hodge Cycles" note="H3 interval reachability envelopes [V_min, V_max], HydroSheaf coboundary cut edges, and Combinatorial Hodge cycle detection.">
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))', gap: '1rem' }}>
            <div>
              <h3>H3 Interval Reachability Tubes</h3>
              {v2Overlay.reachability_tubes ? (
                <TableWrap>
                  <table>
                    <thead><tr><th>H3 Cell</th><th>Lower V_min (L)</th><th>Upper V_max (L)</th></tr></thead>
                    <tbody>
                      {Object.entries(v2Overlay.reachability_tubes).map(([cell, [lo, hi]]) => (
                        <tr key={cell}><td><code>{cell}</code></td><td>{lo.toLocaleString()}</td><td>{hi.toLocaleString()}</td></tr>
                      ))}
                    </tbody>
                  </table>
                </TableWrap>
              ) : <Empty>No tubes available.</Empty>}
            </div>
            <div>
              <h3>Sheaf Coboundary Edges (E_F = {v2Overlay.sheaf_coboundary.dirichlet_energy.toFixed(2)})</h3>
              {v2Overlay.sheaf_coboundary.edge_residuals ? (
                <TableWrap>
                  <table>
                    <thead><tr><th>Edge</th><th>(delta x)_e</th><th>Cut Status</th></tr></thead>
                    <tbody>
                      {v2Overlay.sheaf_coboundary.edge_residuals.map((e) => (
                        <tr key={`${e.u}-${e.v}`}>
                          <td><code>{e.u.slice(0, 7)}→{e.v.slice(0, 7)}</code></td>
                          <td><code>{e.delta_e}</code></td>
                          <td><strong>{Math.abs(e.delta_e) > 5 ? 'SPIKE_CUT' : 'COHERENT'}</strong></td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </TableWrap>
              ) : <Empty>No sheaf edge data.</Empty>}
            </div>
          </div>
        </Card>
      )}
    </div>
  );
}
