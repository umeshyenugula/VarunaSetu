import { useEffect, useState } from 'react';
import { platformApi } from '../api/platformClient';
import { Banner, Button, Card, Empty, Metric, TableWrap } from '../ui';

export default function MLIntelligence() {
  const [models, setModels] = useState<Array<{ model_id: string; model_name: string; model_type?: string; why_chosen?: string; version: string; status: string; drift_status: string; eval_metrics: Record<string, number> }>>([]);
  const [forecasts, setForecasts] = useState<Array<{ id: string; model_id: string; horizon: string; value: number | null; lower_95: number | null; upper_95: number | null; unit: string; data_class: string; explanation: string }>>([]);
  const [anomalies, setAnomalies] = useState<Array<{ id: string; anomaly_type: string; score: number; flagged: boolean; explanation: string }>>([]);
  const [note, setNote] = useState('');
  const [error, setError] = useState<string | null>(null);

  async function load() {
    setError(null);
    try {
      const [mRes, fRes, aRes] = await Promise.all([platformApi.getMLModels(), platformApi.listMLForecasts(), platformApi.listMLAnomalies()]);
      setModels(mRes.items ?? []);
      setNote(mRes.advisory_note ?? '');
      setForecasts(fRes.items ?? []);
      setAnomalies(aRes.items ?? []);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load ML intelligence');
    }
  }

  async function predict() {
    setError(null);
    try {
      await platformApi.runMLPrediction();
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Prediction failed');
    }
  }

  useEffect(() => { void load(); }, []);

  return (
    <div style={{ display: 'grid', gap: '1.25rem' }}>
      {error && <Banner tone="error">{error}</Banner>}
      <Banner tone="info">{note || 'Advisory ML only: never certifies water safety or directly authorizes water credits.'}</Banner>
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(150px, 1fr))', gap: '1rem' }}>
        <Metric label="Registered ML Models" value={models.length} />
        <Metric label="Active Forecasts" value={forecasts.length} />
        <Metric label="Advisory Anomalies" value={anomalies.length} />
      </div>

      <Card title="Forecasts & Confidence Intervals" actions={<Button variant="primary" onClick={() => void predict()}>Run Advisory Predictions</Button>}>
        {forecasts.length === 0 ? <Empty>Click "Run Advisory Predictions" to generate rainfall (1h–24h) and demand (1d/7d) forecasts.</Empty> : (
          <TableWrap>
            <table>
              <thead><tr><th>Model</th><th>Horizon</th><th>Predicted</th><th>95% CI</th><th>Class</th><th>Explanation</th></tr></thead>
              <tbody>
                {forecasts.slice(-14).reverse().map((f) => (
                  <tr key={f.id}>
                    <td><code>{f.model_id}</code></td><td>{f.horizon}</td>
                    <td>{f.value !== null ? `${f.value} ${f.unit}` : 'UNAVAILABLE'}</td>
                    <td>{f.lower_95 !== null && f.upper_95 !== null ? `[${f.lower_95}, ${f.upper_95}]` : '—'}</td>
                    <td><strong>{f.data_class}</strong></td><td>{f.explanation}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </TableWrap>
        )}
      </Card>

      <Card title="ML Model Registry, Architecture & Trained Metrics" note="Models trained and evaluated on 15,000-row telemetry split; strictly advisory and isolated from credit authorization.">
        <TableWrap>
          <table>
            <thead><tr><th>Model ID</th><th>Name & Architecture</th><th>Why Chosen</th><th>Status</th><th>Drift</th><th>Trained Eval Metrics</th></tr></thead>
            <tbody>
              {models.map((m) => (
                <tr key={m.model_id}>
                  <td><code>{m.model_id}</code><div style={{ fontSize: '0.75rem', opacity: 0.7 }}>v{m.version}</div></td>
                  <td><strong>{m.model_name}</strong>{m.model_type && <div style={{ fontSize: '0.8rem', opacity: 0.8 }}>{m.model_type}</div>}</td>
                  <td style={{ maxWidth: '280px', fontSize: '0.82rem' }}>{m.why_chosen ?? '—'}</td>
                  <td>{m.status}</td><td><strong>{m.drift_status}</strong></td><td><code>{JSON.stringify(m.eval_metrics)}</code></td>
                </tr>
              ))}
            </tbody>
          </table>
        </TableWrap>
      </Card>
    </div>
  );
}
