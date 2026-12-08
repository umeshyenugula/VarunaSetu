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
] as const;

export default function GeospatialAnalytics() {
  const [layer, setLayer] = useState<string>(LAYERS[0]);
  const [overview, setOverview] = useState<CityOverview | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function load() {
    setError(null);
    try {
      setOverview(await platformApi.cityIntelligence(9));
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
    </div>
  );
}
