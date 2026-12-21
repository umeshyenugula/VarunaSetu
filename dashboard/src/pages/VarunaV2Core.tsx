import { useEffect, useState } from 'react';
import { platformApi } from '../api/platformClient';
import { Badge, Banner, Button, Card, Metric, TableWrap } from '../ui';

export default function VarunaV2Core() {
  const [arch, setArch] = useState<Awaited<ReturnType<typeof platformApi.getV2Architecture>> | null>(null);
  const [ablation, setAblation] = useState<Awaited<ReturnType<typeof platformApi.getV2Ablation>>['items']>([]);
  const [bundle, setBundle] = useState<Awaited<ReturnType<typeof platformApi.runV2Verify>> | null>(null);
  const [checkReport, setCheckReport] = useState<Awaited<ReturnType<typeof platformApi.checkV2Bundle>> | null>(null);
  const [rainMm, setRainMm] = useState(24.5);
  const [sybilMm, setSybilMm] = useState(35.0);
  const [cycleFlow, setCycleFlow] = useState(110.0);
  const [running, setRunning] = useState(false);
  const [checking, setChecking] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function loadInitial() {
    setError(null);
    try {
      const [aRes, bRes, vRes] = await Promise.all([
        platformApi.getV2Architecture(),
        platformApi.getV2Ablation(),
        platformApi.runV2Verify(rainMm, sybilMm, cycleFlow),
      ]);
      setArch(aRes);
      setAblation(bRes.items ?? []);
      setBundle(vRes);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load VarunaSetu v2 Proof Core');
    }
  }

  async function runVerify(e?: React.FormEvent) {
    if (e) e.preventDefault();
    setRunning(true);
    setError(null);
    try {
      const res = await platformApi.runV2Verify(rainMm, sybilMm, cycleFlow);
      setBundle(res);
      setCheckReport(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'v2 verification failed');
    } finally {
      setRunning(false);
    }
  }

  async function verifyBundle() {
    if (!bundle) return;
    setChecking(true);
    setError(null);
    try {
      setCheckReport(await platformApi.checkV2Bundle(bundle));
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Offline bundle verification failed');
    } finally {
      setChecking(false);
    }
  }

  function downloadBundle() {
    if (!bundle) return;
    const blob = new Blob([JSON.stringify(bundle, null, 2)], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = 'varunasetu-v2-proof-bundle.json';
    a.click();
    URL.revokeObjectURL(url);
  }

  useEffect(() => {
    void loadInitial();
  }, []);

  return (
    <div style={{ display: 'grid', gap: '1.25rem' }}>
      {error && <Banner tone="error">{error}</Banner>}
      {arch && (
        <Banner tone="info">
          <strong>{arch.framework} · {arch.invariant}:</strong> <code>{arch.contract}</code>
        </Banner>
      )}

      {bundle && (
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(190px, 1fr))', gap: '1rem' }}>
          <Metric
            label="Mass Continuity Residual"
            value={bundle.mass_balance.max_abs_residual.toExponential(1)}
            hint={bundle.mass_balance.continuity_certified ? 'Certified <= 1e-5' : 'Violation'}
            accent
          />
          <Metric
            label="HydroSheaf Dirichlet E_F"
            value={bundle.sheaf_coboundary.dirichlet_energy.toFixed(2)}
            hint={bundle.sheaf_coboundary.sheaf_flagged ? 'Cut boundary spike flagged' : 'Global section coherent'}
          />
          <Metric
            label="Conformal Gate Verdict"
            value={bundle.conformal_audit.verdict}
            hint={`n_eff=${bundle.conformal_audit.n_eff} · q_hat=${bundle.conformal_audit.q_hat}`}
          />
          <Metric
            label="Hodge Circularity Ratio"
            value={`${(bundle.hodge_cycle.circularity_fraud_ratio * 100).toFixed(1)}%`}
            hint={bundle.hodge_cycle.wash_trading_flagged ? 'Circular wash-trading flagged' : 'Acyclic transfers'}
          />
          <Metric
            label="Tropical & CBF Safety"
            value={bundle.dispatch_opt.safety_certified ? 'Certified' : 'Unsafe'}
            hint={`B_max=${bundle.dispatch_opt.b_max} <= V_cap=${bundle.dispatch_opt.v_cap}`}
          />
          {bundle.peer_prediction && (
            <Metric
              label="Peer-Prediction Payout"
              value={bundle.peer_prediction.payout_utility.toFixed(2)}
              hint={bundle.peer_prediction.strategic_lie_penalized ? `Penalized (honest=${bundle.peer_prediction.honest_baseline_utility.toFixed(2)})` : 'Nash truthful'}
            />
          )}
        </div>
      )}

      <Card
        title="Adversarial Verification & Proof-Carrying Simulator (Plane B -> Plane A)"
        note="Stress-test Diff-VarunaGNN continuity, HydroSheaf heterophilic consensus, Spectral Conformal abstention, and Hodge wash-trading."
      >
        <form onSubmit={runVerify} style={{ display: 'flex', flexWrap: 'wrap', gap: '1rem', alignItems: 'end' }}>
          <label style={{ display: 'grid', gap: '0.25rem', fontSize: '0.82rem' }}>
            <span>Rainfall Forcing (mm)</span>
            <input type="number" step="0.5" value={rainMm} onChange={(e) => setRainMm(Number(e.target.value))} />
          </label>
          <label style={{ display: 'grid', gap: '0.25rem', fontSize: '0.82rem' }}>
            <span>Sybil Cell Boost (mm)</span>
            <input type="number" step="1" value={sybilMm} onChange={(e) => setSybilMm(Number(e.target.value))} />
          </label>
          <label style={{ display: 'grid', gap: '0.25rem', fontSize: '0.82rem' }}>
            <span>3-Cycle Return Flow (kL)</span>
            <input type="number" step="5" value={cycleFlow} onChange={(e) => setCycleFlow(Number(e.target.value))} />
          </label>
          <Button type="submit" variant="primary" disabled={running}>
            {running ? 'Verifying…' : 'Run Proof-Carrying Bundle'}
          </Button>
          {bundle && (
            <>
              <Button type="button" onClick={() => void verifyBundle()} disabled={checking}>
                {checking ? 'Checking…' : 'One-Click Verify Bundle'}
              </Button>
              <Button type="button" onClick={downloadBundle}>Export JSON Bundle</Button>
            </>
          )}
        </form>

        {checkReport && (
          <div style={{ marginTop: '1rem' }}>
            <Banner tone={checkReport.all_passed ? 'info' : 'error'}>
              <strong>Zero-ML Certificate Audit:</strong> {checkReport.all_passed ? 'ALL 7 CERTIFICATES PASSED' : 'VERIFICATION FAILED'}
            </Banner>
            <TableWrap>
              <table>
                <thead><tr><th>Certificate</th><th>Status</th><th>Verification Detail</th></tr></thead>
                <tbody>
                  {checkReport.checks.map((c) => (
                    <tr key={c.certificate}>
                      <td><code>{c.certificate}</code></td>
                      <td><Badge state={c.pass ? 'ACCEPT' : 'QUARANTINE'} /></td>
                      <td><code>{c.detail}</code></td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </TableWrap>
          </div>
        )}

        {bundle && (
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))', gap: '1rem', marginTop: '1rem' }}>
            <div style={{ border: '1px solid var(--line)', borderRadius: '10px', padding: '12px', background: 'var(--surface-2)' }}>
              <div style={{ fontFamily: 'var(--font-mono)', fontSize: '10px', fontWeight: 600, textTransform: 'uppercase', color: 'var(--muted)' }}>
                Formal Invariant · Ed25519 Merkle Anchor
              </div>
              <p style={{ fontSize: '12px', marginTop: '6px' }}>
                <code>root_stac</code>: <code>{bundle.catchment_prior.root_stac.slice(0, 20)}…</code>
              </p>
              <p style={{ fontSize: '12px', marginTop: '4px' }}>
                <code>ledger_ckpt.sig</code>: <code>{bundle.ledger_ckpt.root_hex.slice(0, 20)}…</code>
              </p>
              <p style={{ fontSize: '12px', marginTop: '4px' }}>
                Offline check: <code>varuna-verify ledger ledger_ckpt.sig</code>
              </p>
            </div>
            <div style={{ border: '1px solid var(--line)', borderRadius: '10px', padding: '12px', background: 'var(--surface-2)' }}>
              <div style={{ fontFamily: 'var(--font-mono)', fontSize: '10px', fontWeight: 600, textTransform: 'uppercase', color: 'var(--muted)' }}>
                Z3 QF_LRA Safety Certificate (safety_proof.smt2)
              </div>
              <pre style={{ margin: '6px 0 0', fontSize: '11px', overflowX: 'auto', fontFamily: 'var(--font-mono)' }}>
                {bundle.dispatch_opt.safety_proof_smt2}
              </pre>
            </div>
          </div>
        )}
      </Card>

      {arch && (
        <Card title="Architectural Inversion Hierarchy & Six-Stage Pipeline" note="Plane B Scientific Core decoupled from Plane A Zero-ML Go Runtime and Plane C Audit UI.">
          <TableWrap>
            <table>
              <thead>
                <tr><th>Architectural Tier</th><th>Role in Unified System</th></tr>
              </thead>
              <tbody>
                {arch.planes.map((p) => (
                  <tr key={p.tier}><td><strong>{p.tier}</strong></td><td>{p.role}</td></tr>
                ))}
              </tbody>
            </table>
          </TableWrap>
        </Card>
      )}

      <Card title="Comparative Ablation Study (B1–B7)" note="Hyderabad watershed topology benchmark across 10 random seeds (Sybil F1, Storm FRR, Mass Error, Hodge Recall).">
        <TableWrap>
          <table>
            <thead>
              <tr><th>Config</th><th>Description</th><th>Sybil F1</th><th>Storm FRR</th><th>Mass Err</th><th>Hodge Recall</th><th>Certified</th></tr>
            </thead>
            <tbody>
              {ablation.map((row) => (
                <tr key={row.id}>
                  <td><code>{row.id}</code></td>
                  <td><strong>{row.name}</strong></td>
                  <td>{(row.sybil_f1 * 100).toFixed(2)}%</td>
                  <td>{(row.storm_frr * 100).toFixed(1)}%</td>
                  <td><code>{row.mass_err}</code></td>
                  <td>{(row.hodge_recall * 100).toFixed(1)}%</td>
                  <td><Badge state={row.certified ? 'ACCEPT' : 'PROVISIONAL_ESCROW'} /></td>
                </tr>
              ))}
            </tbody>
          </table>
        </TableWrap>
      </Card>
    </div>
  );
}
