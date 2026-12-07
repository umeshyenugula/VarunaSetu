import { useEffect, useState } from 'react';
import { platformApi, type PlatformBuilding, type WaterAccount } from '../api/platformClient';
import { Banner, Button, Card, Empty, Metric, TableWrap } from '../ui';

export default function Accounting() {
  const [buildings, setBuildings] = useState<PlatformBuilding[]>([]);
  const [selectedId, setSelectedId] = useState('');
  const [accounts, setAccounts] = useState<WaterAccount[]>([]);
  const [error, setError] = useState<string | null>(null);

  async function loadBuildings() {
    setError(null);
    try {
      const res = await platformApi.listBuildings();
      setBuildings(res.items ?? []);
      if (res.items?.length && !selectedId) {
        setSelectedId(res.items[0].id);
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load buildings');
    }
  }

  async function loadAccounts(bldgId: string) {
    if (!bldgId) return;
    setError(null);
    try {
      const res = await platformApi.getWaterAccounts(bldgId);
      setAccounts(res.items ?? []);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load water accounts');
    }
  }

  async function runReconciliation() {
    if (!selectedId) return;
    setError(null);
    try {
      await platformApi.reconcile(selectedId, 'daily');
      await loadAccounts(selectedId);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Reconciliation failed');
    }
  }

  useEffect(() => {
    void loadBuildings();
  }, []);

  useEffect(() => {
    if (selectedId) void loadAccounts(selectedId);
  }, [selectedId]);

  const latest = accounts[accounts.length - 1];

  return (
    <div style={{ display: 'grid', gap: '1.25rem' }}>
      {error && <Banner tone="error">{error}</Banner>}
      <Card
        title="Building Water Account"
        note="Reconciles S_opening + I = S_closing + O + D without double counting internal transfers."
        actions={
          <div style={{ display: 'flex', gap: '0.5rem', flexWrap: 'wrap' }}>
            <select value={selectedId} onChange={(e) => setSelectedId(e.target.value)} aria-label="Select building">
              {buildings.map((b) => (
                <option key={b.id} value={b.id}>{b.name} ({b.external_id})</option>
              ))}
            </select>
            <Button variant="primary" onClick={() => void runReconciliation()} disabled={!selectedId}>Run reconciliation</Button>
            {selectedId && (
              <a className="btn" href={platformApi.reportCsvUrl(selectedId)} download>Download CSV</a>
            )}
            <a className="btn" href="#/sim3d?mode=accounting">Simulate in 3D →</a>
          </div>
        }
      >
        {latest ? (
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(160px, 1fr))', gap: '1rem' }}>
            <Metric label="Opening storage (L)" value={Math.round(latest.opening_storage_litres)} />
            <Metric label="Total inflow (L)" value={Math.round(latest.total_inflow_litres)} hint={`M:${Math.round(latest.municipal_inflow_litres)} B:${Math.round(latest.borewell_inflow_litres)} T:${Math.round(latest.tanker_inflow_litres)} R:${Math.round(latest.rainwater_inflow_litres)}`} />
            <Metric label="Consumption (L)" value={Math.round(latest.consumption_litres)} />
            <Metric label="Closing storage (L)" value={Math.round(latest.closing_storage_litres)} />
            <Metric label="Unexplained diff (L)" value={Math.round(latest.unexplained_diff_litres)} hint={latest.status} />
          </div>
        ) : (
          <Empty>No reconciliation records yet for the selected building.</Empty>
        )}
      </Card>

      {accounts.length > 0 && (
        <Card title="Reconciliation history">
          <TableWrap>
            <table>
              <thead>
                <tr>
                  <th>Period</th>
                  <th>Status</th>
                  <th>Opening (L)</th>
                  <th>Inflow (L)</th>
                  <th>Consumption (L)</th>
                  <th>Closing (L)</th>
                  <th>Unexplained D (L)</th>
                  <th>Provenance</th>
                </tr>
              </thead>
              <tbody>
                {accounts.map((a) => (
                  <tr key={a.id}>
                    <td>{a.period_type}</td>
                    <td><strong>{a.status}</strong></td>
                    <td>{a.opening_storage_litres.toFixed(1)}</td>
                    <td>{a.total_inflow_litres.toFixed(1)}</td>
                    <td>{a.consumption_litres.toFixed(1)}</td>
                    <td>{a.closing_storage_litres.toFixed(1)}</td>
                    <td>{a.unexplained_diff_litres.toFixed(1)}</td>
                    <td>{a.is_simulated ? 'SIMULATED' : 'MEASURED'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </TableWrap>
        </Card>
      )}
    </div>
  );
}
