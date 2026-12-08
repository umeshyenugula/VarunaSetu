import { useEffect, useState } from 'react';
import { platformApi, type AllocPlan, type BankDemandRequest, type BankSurplusOffer } from '../api/platformClient';
import { Banner, Button, Card, Empty, Metric, TableWrap } from '../ui';

const QUALITY_TONE: Record<string, string> = { POTABLE: 'accept', NON_POTABLE: 'escrow', UNKNOWN: '', REJECTED: 'quarantine' };

/** Supply vs demand as two square gauges on one scale, with litre values. */
function SupplyDemand({ surplus, demand }: { surplus: number; demand: number }) {
  const max = Math.max(surplus, demand, 1);
  const row = (label: string, value: number, color: string) => (
    <div className="meter" style={{ gridTemplateColumns: '120px 1fr' }}>
      <b>{label} {value.toLocaleString()} L</b>
      <div className="meter-bar"><i style={{ width: `${(value / max) * 100}%`, background: color }} /></div>
    </div>
  );
  return (
    <div style={{ display: 'grid', gap: 10 }}>
      {row('Supply', surplus, 'var(--accent)')}
      {row('Demand', demand, 'var(--escrow)')}
    </div>
  );
}

export default function RainwaterBank() {
  const [surplus, setSurplus] = useState<BankSurplusOffer[]>([]);
  const [demand, setDemand] = useState<BankDemandRequest[]>([]);
  const [matchPlan, setMatchPlan] = useState<AllocPlan | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function load() {
    setError(null);
    try {
      const [sRes, dRes] = await Promise.all([platformApi.listBankSurplus(), platformApi.listBankDemand()]);
      setSurplus(sRes.items ?? []);
      setDemand(dRes.items ?? []);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load Rainwater Bank');
    }
  }

  async function runMatch() {
    setError(null);
    try {
      setMatchPlan(await platformApi.matchBank(''));
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Matching failed');
    }
  }

  async function seedBank() {
    setError(null);
    try {
      await platformApi.seedDemo100();
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Seed failed');
    }
  }

  useEffect(() => {
    void load();
  }, []);

  return (
    <div style={{ display: 'grid', gap: '1.25rem' }}>
      {error && <Banner tone="error">{error}</Banner>}
      <Banner tone="info">
        <strong>How Rainwater Bank Works:</strong> (1) Enroll buildings with sharing permissions &amp; safety reserves → (2) Discover eligible surplus only after reserving essential storage &amp; 24h demand → (3) Match surplus donors with deficit buildings → (4) Operator approves tanker/hydraulic plan → (5) Confirm delivery &amp; issue verified water credits.
      </Banner>
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(160px, 1fr))', gap: '1rem' }}>
        <Metric label="Eligible surplus offers" value={surplus.length} accent />
        <Metric label="Open demand requests" value={demand.length} />
        <Metric label="Matched volume (L)" value={Math.round(matchPlan?.total_allocated_litres ?? 0)} />
      </div>
      {(surplus.length > 0 || demand.length > 0) && (
        <Card title="Supply vs demand" note="Total eligible surplus against total requested litres, on one scale." flush>
          <div className="card-body">
            <SupplyDemand
              surplus={surplus.reduce((s, o) => s + o.eligible_surplus_litres, 0)}
              demand={demand.reduce((s, d) => s + d.requested_litres, 0)}
            />
          </div>
        </Card>
      )}

      <Card
        title="Supply-Demand Matching"
        actions={
          <div style={{ display: 'flex', gap: '0.5rem', flexWrap: 'wrap' }}>
            <Button onClick={() => void seedBank()}>Seed 100-Building Bank Network</Button>
            <Button onClick={() => void load()}>Refresh</Button>
            <Button variant="primary" onClick={() => void runMatch()}>Match surplus & demand</Button>
          </div>
        }
      >
        {matchPlan ? (
          <div>
            <p>Plan <code>{matchPlan.id}</code> · Status: <strong>{matchPlan.status}</strong> · Allocated: <strong>{matchPlan.total_allocated_litres} L</strong> · Unmet: <strong>{matchPlan.total_unmet_demand_litres} L</strong></p>
            {(matchPlan.items ?? []).length > 0 && (
              <TableWrap>
                <table>
                  <thead><tr><th>Supply</th><th>Demand</th><th>Mode</th><th>Qty (L)</th><th>Cost</th><th>Explanation</th></tr></thead>
                  <tbody>
                    {matchPlan.items!.map((it, i) => (
                      <tr key={i}><td><code>{it.supply_node_id}</code></td><td><code>{it.demand_node_id}</code></td><td>{it.transfer_mode}</td><td>{it.recommended_litres}</td><td>{it.estimated_cost}</td><td>{it.explanation}</td></tr>
                    ))}
                  </tbody>
                </table>
              </TableWrap>
            )}
          </div>
        ) : (
          <Empty>Click "Match surplus & demand" to generate a constrained allocation recommendation.</Empty>
        )}
      </Card>

      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))', gap: '1rem' }}>
        <Card title="Eligible Surplus Offers">
          {surplus.length === 0 ? <Empty>No surplus offers registered.</Empty> : (
            <TableWrap><table><thead><tr><th>Building</th><th>Ward</th><th>Surplus (L)</th><th>Quality</th><th>Status</th></tr></thead><tbody>
              {surplus.map((s) => <tr key={s.id}><td><code>{s.building_id}</code></td><td>{s.ward_id || '—'}</td><td>{s.eligible_surplus_litres}</td><td><span className={`badge ${QUALITY_TONE[s.water_quality_status] ?? ''}`}>{s.water_quality_status}</span></td><td>{s.status}</td></tr>)}
            </tbody></table></TableWrap>
          )}
        </Card>
        <Card title="Demand Requests">
          {demand.length === 0 ? <Empty>No demand requests registered.</Empty> : (
            <TableWrap><table><thead><tr><th>Building</th><th>Ward</th><th>Requested (L)</th><th>Quality</th><th>Status</th></tr></thead><tbody>
              {demand.map((d) => <tr key={d.id}><td><code>{d.building_id}</code></td><td>{d.ward_id || '—'}</td><td>{d.requested_litres}</td><td>{d.required_quality}</td><td>{d.status}</td></tr>)}
            </tbody></table></TableWrap>
          )}
        </Card>
      </div>
    </div>
  );
}
