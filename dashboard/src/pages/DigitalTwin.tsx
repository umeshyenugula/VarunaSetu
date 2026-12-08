import { useEffect, useState } from 'react';
import { platformApi, type EvaluationReport, type ScenarioSpec, type TwinRun } from '../api/platformClient';
import { Badge, Banner, Button, Card, Empty, Metric, TableWrap } from '../ui';

export default function DigitalTwin() {
  const [scenarios, setScenarios] = useState<ScenarioSpec[]>([]);
  const [selectedSc, setSelectedSc] = useState('municipal_interruption');
  const [seed, setSeed] = useState('42');
  const [rainOverride, setRainOverride] = useState('');
  const [muniOverride, setMuniOverride] = useState('');
  const [demandOverride, setDemandOverride] = useState('1.0');
  const [injectFault, setInjectFault] = useState(false);
  const [run, setRun] = useState<TwinRun | null>(null);
  const [evalReport, setEvalReport] = useState<EvaluationReport | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    platformApi.listScenarios()
      .then((res) => setScenarios(res.items ?? []))
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load scenarios'));
  }, []);

  async function start() {
    setError(null);
    setEvalReport(null);
    try {
      const overrides: Record<string, unknown> = { inject_fault: injectFault };
      if (rainOverride !== '') overrides.rainfall_mm = Number(rainOverride);
      if (muniOverride !== '') overrides.municipal_factor = Number(muniOverride);
      if (demandOverride !== '') overrides.demand_multiplier = Number(demandOverride);
      const r = await platformApi.startSim(selectedSc, Number(seed) || 42, false, overrides);
      setRun(r);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not start simulation');
    }
  }

  async function step() {
    if (!run) return;
    try {
      setRun(await platformApi.stepSim(run.id));
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Step failed');
    }
  }

  async function evaluate() {
    if (!run) return;
    try {
      setEvalReport(await platformApi.evaluateSim(run.id));
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Evaluation failed');
    }
  }

  return (
    <div style={{ display: 'grid', gap: '1.25rem' }}>
      {error && <Banner tone="error">{error}</Banner>}
      <Card title="Urban Water Digital Twin (SIMULATED)" note="Executes 10 real-world scenarios through the verification & accounting pipeline with hidden ground-truth evaluation.">
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: '0.75rem', alignItems: 'end' }}>
          <label style={{ display: 'grid', gap: '0.25rem', fontSize: '0.85rem' }}>
            <span>Scenario</span>
            <select value={selectedSc} onChange={(e) => setSelectedSc(e.target.value)}>
              {scenarios.map((s) => (
                <option key={s.id} value={s.id}>{s.name} ({s.category})</option>
              ))}
            </select>
          </label>
          <label style={{ display: 'grid', gap: '0.25rem', fontSize: '0.85rem' }}>
            <span>Seed</span>
            <input type="number" value={seed} onChange={(e) => setSeed(e.target.value)} style={{ width: '80px' }} />
          </label>
          <label style={{ display: 'grid', gap: '0.25rem', fontSize: '0.85rem' }}>
            <span>Rainfall (mm)</span>
            <input type="number" value={rainOverride} onChange={(e) => setRainOverride(e.target.value)} placeholder="auto" style={{ width: '80px' }} />
          </label>
          <label style={{ display: 'grid', gap: '0.25rem', fontSize: '0.85rem' }}>
            <span>Muni Factor (0–1)</span>
            <input type="number" step="0.1" min="0" max="1" value={muniOverride} onChange={(e) => setMuniOverride(e.target.value)} placeholder="auto" style={{ width: '90px' }} />
          </label>
          <label style={{ display: 'grid', gap: '0.25rem', fontSize: '0.85rem' }}>
            <span>Demand Mult</span>
            <input type="number" step="0.1" min="0.2" max="3" value={demandOverride} onChange={(e) => setDemandOverride(e.target.value)} style={{ width: '80px' }} />
          </label>
          <label style={{ display: 'flex', gap: '0.35rem', alignItems: 'center', fontSize: '0.85rem' }}>
            <input type="checkbox" checked={injectFault} onChange={(e) => setInjectFault(e.target.checked)} />
            <span>Inject Fault</span>
          </label>
          <Button variant="accent" onClick={() => void start()}>Start scenario</Button>
          <Button onClick={() => void step()} disabled={!run || run.status === 'COMPLETED' || run.status === 'STOPPED'}>Step (+1h)</Button>
          <Button onClick={() => void evaluate()} disabled={!run}>Evaluate ground truth</Button>
        </div>
      </Card>

      {run && (
        <>
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(160px, 1fr))', gap: '1rem' }}>
            <Metric label="Run status" value={run.status} accent={run.status === 'RUNNING'} hint={`Step ${run.step_count}/${run.max_steps}`} />
            <Metric label="Sim clock" value={new Date(run.sim_clock_current).toISOString().slice(0, 16).replace("T", " ")} />
            <Metric label="Virtual buildings" value={run.buildings?.length ?? 0} />
            <Metric label="Telemetry events" value={run.events?.length ?? 0} />
          </div>
          <div className="meter" style={{ gridTemplateColumns: '1fr' }}>
            <div className="meter-bar" style={{ height: 6 }}><i style={{ width: `${Math.round((run.step_count / Math.max(1, run.max_steps)) * 100)}%` }} /></div>
          </div>

          {evalReport && (
            <Card title="Ground Truth Evaluation" note={evalReport.known_limitations_note || 'Compares hidden ground truth against verification decisions.'}>
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(140px, 1fr))', gap: '1rem' }}>
                <Metric label="Precision" value={evalReport.precision} />
                <Metric label="Recall" value={evalReport.recall} />
                <Metric label="F1 Score" value={evalReport.f1_score} />
                <Metric label="TP / TN / FP / FN" value={`${evalReport.true_positives}/${evalReport.true_negatives}/${evalReport.false_positives}/${evalReport.false_negatives}`} />
                <Metric label="Mean Error (L)" value={evalReport.mean_measurement_error_litres} />
              </div>
            </Card>
          )}

          <Card title="Virtual building states">
            <TableWrap>
              <table>
                <thead>
                  <tr>
                    <th>Building</th>
                    <th>Category</th>
                    <th>H3 Cell</th>
                    <th>Storage (L)</th>
                    <th>Capacity (L)</th>
                    <th>Fill level</th>
                    <th>Sensor Health</th>
                  </tr>
                </thead>
                <tbody>
                  {(run.buildings ?? []).map((b) => (
                    <tr key={b.id}>
                      <td>{b.name}</td>
                      <td>{b.category}</td>
                      <td><code>{b.h3_index}</code></td>
                      <td>{Math.round(b.storage_litres).toLocaleString()}</td>
                      <td>{Math.round(b.tank_capacity_l).toLocaleString()}</td>
                      <td style={{ minWidth: 110 }}>
                        <div className="meter-bar">
                          <i style={{ width: `${Math.min(100, Math.round((b.storage_litres / Math.max(1, b.tank_capacity_l)) * 100))}%`, background: b.storage_litres / Math.max(1, b.tank_capacity_l) < 0.2 ? 'var(--quarantine)' : 'var(--accent)' }} />
                        </div>
                      </td>
                      <td><span className={`badge ${b.sensor_health === 'HEALTHY' ? 'accept' : b.sensor_health === 'DEGRADED' ? 'escrow' : 'quarantine'}`}>{b.sensor_health}</span></td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </TableWrap>
          </Card>

          <Card title="Recent simulation telemetry events">
            {run.events.length === 0 ? <Empty>No events yet.</Empty> : (
              <TableWrap>
                <table>
                  <thead>
                    <tr>
                      <th>Sim Time</th>
                      <th>Building</th>
                      <th>Reported (L)</th>
                      <th>Decision</th>
                      <th>Reason</th>
                    </tr>
                  </thead>
                  <tbody>
                    {run.events.slice(-20).reverse().map((ev, i) => (
                      <tr key={i}>
                        <td>{new Date(ev.sim_time).toISOString().slice(11, 16)}</td>
                        <td><code>{ev.building_id}</code></td>
                        <td>{ev.reported_litres.toFixed(1)}</td>
                        <td><Badge state={ev.decision} /></td>
                        <td><code>{ev.reason}</code></td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </TableWrap>
            )}
          </Card>
        </>
      )}
    </div>
  );
}
