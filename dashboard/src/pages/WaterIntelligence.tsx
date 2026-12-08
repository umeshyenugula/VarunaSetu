import { useEffect, useState } from 'react';
import SankeyDiagram from '../components/SankeyDiagram';
import { platformApi } from '../api/platformClient';
import { Banner, Button, Card, Empty, Metric, TableWrap } from '../ui';

export default function WaterIntelligence() {
  const [exec, setExec] = useState<Awaited<ReturnType<typeof platformApi.getExecutiveMetrics>> | null>(null);
  const [catalog, setCatalog] = useState<Array<{ metric_id: string; domain: string; formula: string; unit: string; missing_data_policy: string }>>([]);
  const [error, setError] = useState<string | null>(null);

  async function load() {
    setError(null);
    try {
      const [eRes, cRes] = await Promise.all([platformApi.getExecutiveMetrics(), platformApi.getMetricsCatalog()]);
      setExec(eRes);
      setCatalog(cRes.items ?? []);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load water metrics');
    }
  }

  useEffect(() => { void load(); }, []);

  return (
    <div style={{ display: 'grid', gap: '1.25rem' }}>
      {error && <Banner tone="error">{error}</Banner>}
      {exec && (
        <>
          <Banner tone="info">
            Metrics Engine <code>{exec.version}</code> · Classification: <strong>{exec.data_class}</strong> · Verified Water Fraction:{' '}
            <strong>{exec.verified_fraction !== null ? `${Math.round(exec.verified_fraction * 100)}%` : 'UNAVAILABLE'}</strong>
          </Banner>
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(150px, 1fr))', gap: '1rem' }}>
            <Metric label="Collected RWH (L)" value={Math.round(exec.total_collected_rwh_l ?? 0)} />
            <Metric label="Verified Volume (L)" value={Math.round(exec.verified_volume_l ?? 0)} />
            <Metric label="Current Storage (L)" value={Math.round(exec.current_storage_l ?? 0)} hint={`Cap: ${Math.round(exec.max_capacity_l ?? 0).toLocaleString()} L`} />
            <Metric label="Consumption (L)" value={Math.round(exec.total_consumption_l ?? 0)} />
            <Metric label="Est. Losses / Diff (L)" value={Math.round(exec.estimated_losses_l ?? 0)} />
          </div>
          <Card title="Data Insulation & Provenance Metrics" note="Strict isolation between verified physical measurements, provisional escrow, quarantined anomalies, simulated runs, and advisory ML.">
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: '1rem' }}>
              <Metric
                label="Verified Isolation"
                value={exec.data_insulation?.verified_fraction != null ? `${(exec.data_insulation.verified_fraction * 100).toFixed(1)}%` : 'N/A'}
                hint={`${Math.round(exec.data_insulation?.verified_volume_l ?? exec.verified_volume_l ?? 0).toLocaleString()} L accepted`}
              />
              <Metric
                label="Escrow Holdback"
                value={exec.data_insulation?.escrowed_fraction != null ? `${(exec.data_insulation.escrowed_fraction * 100).toFixed(1)}%` : 'N/A'}
                hint={`${Math.round(exec.data_insulation?.escrowed_volume_l ?? 0).toLocaleString()} L awaiting peers`}
              />
              <Metric
                label="Quarantine Isolation"
                value={exec.data_insulation?.quarantined_fraction != null ? `${(exec.data_insulation.quarantined_fraction * 100).toFixed(1)}%` : 'N/A'}
                hint={`${Math.round(exec.data_insulation?.quarantined_volume_l ?? 0).toLocaleString()} L isolated`}
              />
              <Metric
                label="Sim vs Real"
                value={exec.data_insulation?.provenance_separation === 'STRICT_ISOLATED' ? 'Strict' : (exec.data_insulation?.provenance_separation ?? 'Strict')}
                hint={`${exec.data_insulation?.simulated_records_isolated ?? 0} sim · ${exec.data_insulation?.real_records_count ?? 0} real`}
              />
              <Metric
                label="Missing-Data Policy"
                value={exec.data_insulation?.missing_data_policy === 'NO_ZERO_SUBSTITUTION' ? 'No Zero-Fill' : (exec.data_insulation?.missing_data_policy ?? 'No Zero-Fill')}
                hint="Null / UNAVAILABLE preserved"
              />
              <Metric
                label="Advisory ML"
                value={exec.data_insulation?.advisory_ml_isolated !== false ? 'Isolated' : 'Unbound'}
                hint="No credit or safety authority"
              />
            </div>
          </Card>
          {exec.sankey && (
            <Card title="Interactive Water Balance Sankey" note="Rainfall → Rooftop Runoff → Collection → Storage → Consumption / Unaccounted" actions={<Button onClick={() => void load()}>Refresh</Button>}>
              <SankeyDiagram data={exec.sankey} dataClass={exec.data_class} />
            </Card>
          )}
        </>
      )}
      <Card title="Versioned Water Metrics Catalog" note="Every metric defines its formula, unit, and missing-data policy (never silently substituted with zero).">
        {catalog.length === 0 ? <Empty>No metrics catalog loaded.</Empty> : (
          <TableWrap>
            <table>
              <thead><tr><th>Metric ID</th><th>Domain</th><th>Formula</th><th>Unit</th><th>Missing-Data Policy</th></tr></thead>
              <tbody>
                {catalog.map((m) => (
                  <tr key={m.metric_id}><td><code>{m.metric_id}</code></td><td>{m.domain}</td><td><code>{m.formula}</code></td><td>{m.unit}</td><td>{m.missing_data_policy}</td></tr>
                ))}
              </tbody>
            </table>
          </TableWrap>
        )}
      </Card>
    </div>
  );
}
