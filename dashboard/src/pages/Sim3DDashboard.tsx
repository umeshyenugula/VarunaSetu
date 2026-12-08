import { useEffect, useState } from 'react';
import Sim3DCanvas, { type Sim3DMode } from '../components/Sim3DCanvas';
import { platformApi, type EvaluationReport, type ScenarioSpec, type TwinRun } from '../api/platformClient';
import { Badge, Banner, Button, Card, Empty, Metric, TableWrap } from '../ui';

interface ExtendedTwinRun extends TwinRun {
  mean_wis?: number;
  credits_issued_kl?: number;
  buildings: Array<TwinRun['buildings'][number] & {
    wis_score?: number;
    last_account?: {
      opening_storage_litres: number;
      municipal_inflow_litres: number;
      borewell_inflow_litres: number;
      tanker_inflow_litres: number;
      rainwater_inflow_litres: number;
      total_inflow_litres: number;
      consumption_litres: number;
      closing_storage_litres: number;
      unexplained_diff_litres: number;
      status: string;
    };
  }>;
  last_allocation_plan?: {
    id: string;
    total_allocated_litres: number;
    total_unmet_demand_litres: number;
    estimated_total_cost: number;
    items?: Array<{ supply_node_id: string; demand_node_id: string; recommended_litres: number; distance_km?: number; estimated_cost?: number }>;
  };
}

export default function Sim3DDashboard() {
  const initialMode = (() => {
    const hash = window.location.hash;
    const qIdx = hash.indexOf('?');
    if (qIdx >= 0) {
      const m = new URLSearchParams(hash.slice(qIdx + 1)).get('mode');
      if (m === 'building' || m === 'rainwater' || m === 'accounting' || m === 'allocation' || m === 'credits' || m === 'city') {
        return m as Sim3DMode;
      }
    }
    return 'building';
  })();
  const [mode, setMode] = useState<Sim3DMode>(initialMode);
  const [scenarios, setScenarios] = useState<ScenarioSpec[]>([]);
  const [selectedSc, setSelectedSc] = useState('combined_full_platform_e2e');
  const [seed, setSeed] = useState('42');
  const [rainMM, setRainMM] = useState('20');
  const [muniFactor, setMuniFactor] = useState('0.5');
  const [demandMult, setDemandMult] = useState('1.0');
  const [injectFault, setInjectFault] = useState(false);

  const [run, setRun] = useState<ExtendedTwinRun | null>(null);
  const [selectedBldgId, setSelectedBldgId] = useState('');
  const [evalReport, setEvalReport] = useState<EvaluationReport | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    platformApi.listScenarios()
      .then((res) => {
        const items = res.items ?? [];
        setScenarios(items);
        if (items.length && !items.some((s) => s.id === selectedSc)) {
          setSelectedSc(items[0].id);
        }
      })
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load scenarios'));
  }, []);

  async function start(autoStep: boolean) {
    setError(null);
    setEvalReport(null);
    try {
      const overrides: Record<string, unknown> = { inject_fault: injectFault };
      if (rainMM !== '') overrides.rainfall_mm = Number(rainMM);
      if (muniFactor !== '') overrides.municipal_factor = Number(muniFactor);
      if (demandMult !== '') overrides.demand_multiplier = Number(demandMult);
      const r = (await platformApi.startSim(selectedSc, Number(seed) || 42, autoStep, overrides)) as ExtendedTwinRun;
      setRun(r);
      if (r.buildings?.length) setSelectedBldgId(r.buildings[0].id);
      if (autoStep) {
        setEvalReport(await platformApi.evaluateSim(r.id));
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not start 3D simulation');
    }
  }

  async function step() {
    if (!run) return;
    setError(null);
    try {
      const r = (await platformApi.stepSim(run.id)) as ExtendedTwinRun;
      setRun(r);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Step failed');
    }
  }

  async function evaluate() {
    if (!run) return;
    setError(null);
    try {
      setEvalReport(await platformApi.evaluateSim(run.id));
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Evaluation failed');
    }
  }

  const combinedCases = scenarios.filter((s) => s.category === 'combined');
  const singleCases = scenarios.filter((s) => s.category !== 'combined');
  const activeSpec = scenarios.find((s) => s.id === selectedSc);
  const selectedBldg = run?.buildings?.find((b) => b.id === selectedBldgId) ?? run?.buildings?.[0];

  return (
    <div style={{ display: 'grid', gap: '1.25rem' }}>
      {error && <Banner tone="error">{error}</Banner>}

      <Card
        title="3D Urban Water Simulation Studio (SIMULATED)"
        note={activeSpec?.description ?? 'Interactive 3D simulation backed by real Go verification, water accounting, WIS, Rainwater Bank allocation, and credit ledger.'}
        actions={
          <div className="segments" role="group" aria-label="3D view mode" style={{ flexWrap: 'wrap' }}>
            <button className={mode === 'building' ? 'on' : ''} onClick={() => setMode('building')}>Building</button>
            <button className={mode === 'rainwater' ? 'on' : ''} onClick={() => setMode('rainwater')}>Rainwater</button>
            <button className={mode === 'accounting' ? 'on' : ''} onClick={() => setMode('accounting')}>Accounting</button>
            <button className={mode === 'allocation' ? 'on' : ''} onClick={() => setMode('allocation')}>Allocation</button>
            <button className={mode === 'credits' ? 'on' : ''} onClick={() => setMode('credits')}>Credits</button>
            <button className={mode === 'city' ? 'on' : ''} onClick={() => setMode('city')}>City</button>
          </div>
        }
      >
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: '0.75rem', alignItems: 'end', marginBottom: '1rem' }}>
          <label style={{ display: 'grid', gap: '0.3rem', fontSize: '0.8rem', fontWeight: 600, minWidth: '280px' }}>
            <span style={{ fontFamily: 'var(--font-mono)', fontSize: '9.5px', letterSpacing: '0.14em', textTransform: 'uppercase', color: 'var(--muted)' }}>Scenario (All Cases &amp; Combined Cases)</span>
            <select value={selectedSc} onChange={(e) => setSelectedSc(e.target.value)}>
              {combinedCases.length > 0 && (
                <optgroup label="Combined Multi-Domain Cases">
                  {combinedCases.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
                </optgroup>
              )}
              <optgroup label="Single & Targeted Cases">
                {singleCases.map((s) => <option key={s.id} value={s.id}>{s.name} ({s.category})</option>)}
              </optgroup>
            </select>
          </label>
          <label style={{ display: 'grid', gap: '0.3rem', fontSize: '0.8rem', fontWeight: 600 }}>
            <span style={{ fontFamily: 'var(--font-mono)', fontSize: '9.5px', letterSpacing: '0.14em', textTransform: 'uppercase', color: 'var(--muted)' }}>Rain (mm)</span>
            <input type="number" value={rainMM} onChange={(e) => setRainMM(e.target.value)} style={{ width: 84 }} />
          </label>
          <label style={{ display: 'grid', gap: '0.3rem', fontSize: '0.8rem', fontWeight: 600 }}>
            <span style={{ fontFamily: 'var(--font-mono)', fontSize: '9.5px', letterSpacing: '0.14em', textTransform: 'uppercase', color: 'var(--muted)' }}>Muni (0–1)</span>
            <input type="number" step="0.1" min="0" max="1" value={muniFactor} onChange={(e) => setMuniFactor(e.target.value)} style={{ width: 84 }} />
          </label>
          <label style={{ display: 'grid', gap: '0.3rem', fontSize: '0.8rem', fontWeight: 600 }}>
            <span style={{ fontFamily: 'var(--font-mono)', fontSize: '9.5px', letterSpacing: '0.14em', textTransform: 'uppercase', color: 'var(--muted)' }}>Demand</span>
            <input type="number" step="0.1" min="0.2" max="3" value={demandMult} onChange={(e) => setDemandMult(e.target.value)} style={{ width: 76 }} />
          </label>
          <label style={{ display: 'grid', gap: '0.3rem', fontSize: '0.8rem', fontWeight: 600 }}>
            <span style={{ fontFamily: 'var(--font-mono)', fontSize: '9.5px', letterSpacing: '0.14em', textTransform: 'uppercase', color: 'var(--muted)' }}>Seed</span>
            <input type="number" value={seed} onChange={(e) => setSeed(e.target.value)} style={{ width: 76 }} />
          </label>
          <label style={{ display: 'flex', gap: '0.35rem', alignItems: 'center', fontSize: '0.85rem' }}>
            <input type="checkbox" checked={injectFault} onChange={(e) => setInjectFault(e.target.checked)} />
            <span>Faults</span>
          </label>
          <Button variant="accent" onClick={() => void start(false)}>Start 3D</Button>
          <Button onClick={() => void step()} disabled={!run || run.status === 'COMPLETED'}>Step +1h</Button>
          <Button onClick={() => void start(true)}>Run All &amp; Evaluate</Button>
          <Button onClick={() => void evaluate()} disabled={!run}>Evaluate</Button>
        </div>

        <Sim3DCanvas
          mode={mode}
          run={run}
          selectedBuildingId={selectedBldgId}
          onSelectBuilding={setSelectedBldgId}
          rainfallMM={Number(rainMM) || 0}
          municipalFactor={Number(muniFactor) || 0}
        />
      </Card>

      {run && (
        <>
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(150px, 1fr))', gap: '1rem' }}>
            <Metric label="Sim Clock" value={new Date(run.sim_clock_current).toISOString().slice(11, 16)} hint={`Step ${run.step_count}/${run.max_steps} (${run.status})`} />
            <Metric label="Mean WIS" value={run.mean_wis ?? 0} hint="0–100 resilience" />
            <Metric label="Credits Issued (kL)" value={Math.round((run.credits_issued_kl ?? 0) * 10) / 10} />
            <Metric label="Allocated (L)" value={Math.round(run.last_allocation_plan?.total_allocated_litres ?? 0)} />
            <Metric label="Selected Storage" value={selectedBldg ? `${Math.round((selectedBldg.storage_litres / selectedBldg.tank_capacity_l) * 100)}%` : '—'} hint={selectedBldg?.name} />
          </div>

          {evalReport && (
            <Card title="Hidden Ground Truth Evaluation" note={evalReport.known_limitations_note || 'Verifier never sees ground truth; evaluator scores decisions after execution.'}>
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(130px, 1fr))', gap: '1rem' }}>
                <Metric label="Precision" value={evalReport.precision} />
                <Metric label="Recall" value={evalReport.recall} />
                <Metric label="F1 Score" value={evalReport.f1_score} />
                <Metric label="TP / TN / FP / FN" value={`${evalReport.true_positives}/${evalReport.true_negatives}/${evalReport.false_positives}/${evalReport.false_negatives}`} />
                <Metric label="Mean Error (L)" value={evalReport.mean_measurement_error_litres} />
              </div>
            </Card>
          )}

          <Card title="Building Water Accounts, WIS & Sensor Health">
            <TableWrap>
              <table>
                <thead><tr><th>Building</th><th>WIS</th><th>Account Status</th><th>Inflow (L)</th><th>Consumed (L)</th><th>Diff D (L)</th><th>Sensor</th></tr></thead>
                <tbody>
                  {(run.buildings ?? []).map((b) => (
                    <tr key={b.id} onClick={() => setSelectedBldgId(b.id)} style={{ cursor: 'pointer' }}>
                      <td><strong>{b.name}</strong></td>
                      <td>{b.wis_score ?? '—'}</td>
                      <td>{b.last_account?.status ?? '—'}</td>
                      <td>{b.last_account ? b.last_account.total_inflow_litres.toFixed(1) : '—'}</td>
                      <td>{b.last_account ? b.last_account.consumption_litres.toFixed(1) : '—'}</td>
                      <td>{b.last_account ? b.last_account.unexplained_diff_litres.toFixed(1) : '—'}</td>
                      <td>{b.sensor_health}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </TableWrap>
          </Card>

          {(run.last_allocation_plan?.items?.length ?? 0) > 0 && (
            <Card title="Rainwater Bank & Tanker Allocation Routes" note={`Total allocated: ${run.last_allocation_plan!.total_allocated_litres} L · Unmet: ${run.last_allocation_plan!.total_unmet_demand_litres} L`}>
              <TableWrap>
                <table>
                  <thead><tr><th>Donor Building</th><th>Receiver Building</th><th>Allocated (L)</th><th>Distance (km)</th><th>Est. Cost</th></tr></thead>
                  <tbody>
                    {run.last_allocation_plan!.items!.map((it, i) => (
                      <tr key={i}><td><code>{it.supply_node_id}</code></td><td><code>{it.demand_node_id}</code></td><td>{it.recommended_litres}</td><td>{it.distance_km ?? 1.5}</td><td>{it.estimated_cost ?? '—'}</td></tr>
                    ))}
                  </tbody>
                </table>
              </TableWrap>
            </Card>
          )}

          <Card title="Live Simulated Telemetry & Decisions">
            {run.events.length === 0 ? <Empty>No events yet.</Empty> : (
              <TableWrap>
                <table>
                  <thead><tr><th>Sim Time</th><th>Building</th><th>Reported (L)</th><th>Decision</th><th>Reason</th></tr></thead>
                  <tbody>
                    {run.events.slice(-14).reverse().map((ev, i) => (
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
