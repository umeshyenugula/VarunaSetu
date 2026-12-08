import { useEffect, useState } from 'react';
import { platformApi, type CityOverview } from '../api/platformClient';
import { Banner, Button, Card, Empty, Metric, TableWrap } from '../ui';

function SourceMix({ cell }: { cell: CityOverview['cells'][number] }) {
  const shares: [string, number][] = [
    ['src-municipal', cell.municipal_share],
    ['src-borewell', cell.borewell_share],
    ['src-tanker', cell.tanker_share],
    ['src-rainwater', cell.rainwater_share],
  ];
  return (
    <div className="mixbar" title={`Municipal ${Math.round(cell.municipal_share * 100)}% · Borewell ${Math.round(cell.borewell_share * 100)}% · Tanker ${Math.round(cell.tanker_share * 100)}% · Rainwater ${Math.round(cell.rainwater_share * 100)}%`}>
      {shares.filter(([, v]) => v > 0).map(([cls, v]) => <span key={cls} className={cls} style={{ width: `${v * 100}%` }} />)}
    </div>
  );
}

export default function CityIntelligence() {
  const [res, setRes] = useState(9);
  const [overview, setOverview] = useState<CityOverview | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function load(r: number) {
    setError(null);
    try {
      setOverview(await platformApi.cityIntelligence(r));
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load city water intelligence');
    }
  }

  useEffect(() => {
    void load(res);
  }, [res]);

  return (
    <div style={{ display: 'grid', gap: '1.25rem' }}>
      {error && <Banner tone="error">{error}</Banner>}
      {overview && (
        <>
          <Banner tone="info">{overview.coverage_limitation}</Banner>
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(160px, 1fr))', gap: '1rem' }}>
            <Metric label="Registered buildings" value={overview.registered_buildings} />
            <Metric label="Reporting buildings" value={overview.reporting_buildings} />
            <Metric label="Data completeness" value={`${Math.round(overview.data_completeness * 100)}%`} />
            <Metric label="Total inflow (L)" value={Math.round(overview.total_inflow_litres)} />
            <Metric label="Aggregate storage (L)" value={Math.round(overview.aggregate_storage_litres)} />
          </div>
        </>
      )}

      <Card
        title="H3 cell-level water intelligence"
        note="Privacy-safe geographical aggregation across participating buildings."
        actions={
          <div style={{ display: 'flex', gap: '0.5rem' }}>
            <select value={res} onChange={(e) => setRes(Number(e.target.value))} aria-label="H3 resolution">
              <option value={7}>H3 Res 7</option>
              <option value={8}>H3 Res 8</option>
              <option value={9}>H3 Res 9</option>
            </select>
            <Button onClick={() => void load(res)}>Refresh</Button>
            <a className="btn" href="#/sim3d?mode=city">Simulate in 3D →</a>
          </div>
        }
      >
        {!overview || (overview.cells ?? []).length === 0 ? (
          <Empty>No reporting H3 cells yet. Register buildings and reconcile accounts to populate city intelligence.</Empty>
        ) : (
          <TableWrap>
            <table>
              <thead>
                <tr>
                  <th>H3 Cell</th>
                  <th>Buildings (Rep/Reg)</th>
                  <th>Completeness</th>
                  <th>Municipal %</th>
                  <th>Borewell %</th>
                  <th>Tanker %</th>
                  <th>Rainwater %</th>
                  <th>Source mix</th>
                  <th>Storage Risk</th>
                </tr>
              </thead>
              <tbody>
                {overview.cells.map((c) => (
                  <tr key={c.h3_index}>
                    <td><code>{c.h3_index}</code></td>
                    <td>{c.reporting_buildings}/{c.registered_buildings}</td>
                    <td>{Math.round(c.data_completeness * 100)}%</td>
                    <td>{Math.round(c.municipal_share * 100)}%</td>
                    <td>{Math.round(c.borewell_share * 100)}%</td>
                    <td>{Math.round(c.tanker_share * 100)}%</td>
                    <td>{Math.round(c.rainwater_share * 100)}%</td>
                    <td style={{ minWidth: 120 }}><SourceMix cell={c} /></td>
                    <td>{c.storage_risk_score.toFixed(2)}</td>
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
