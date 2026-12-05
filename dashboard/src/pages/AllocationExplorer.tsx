import { useEffect, useState } from 'react';
import { platformApi, type AllocPlan } from '../api/platformClient';
import { Banner, Button, Card, Empty, TableWrap } from '../ui';

export default function AllocationExplorer() {
  const [mode, setMode] = useState<'tanker' | 'hydraulic_overflow'>('tanker');
  const [plans, setPlans] = useState<AllocPlan[]>([]);
  const [error, setError] = useState<string | null>(null);

  async function load() {
    setError(null);
    try {
      const res = await platformApi.listAllocPlans('all');
      setPlans(res.items ?? []);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load allocation plans');
    }
  }

  async function generate() {
    setError(null);
    try {
      await platformApi.createAllocPlan('all', mode);
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to generate plan');
    }
  }

  async function decide(id: string, approve: boolean) {
    setError(null);
    try {
      if (approve) await platformApi.approveAllocPlan(id);
      else await platformApi.rejectAllocPlan(id);
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Approval action failed');
    }
  }

  useEffect(() => {
    void load();
  }, []);

  return (
    <div style={{ display: 'grid', gap: '1.25rem' }}>
      {error && <Banner tone="error">{error}</Banner>}
      <Card
        title="Spatial-Graph Allocation Engine"
        note="Tanker routing and hydraulic overflow diversion use separate feasibility models and require manual operator approval."
        actions={
          <div style={{ display: 'flex', gap: '0.5rem' }}>
            <select value={mode} onChange={(e) => setMode(e.target.value as 'tanker' | 'hydraulic_overflow')} aria-label="Allocation mode">
              <option value="tanker">Tanker Routing</option>
              <option value="hydraulic_overflow">Hydraulic Overflow Diversion</option>
            </select>
            <Button variant="primary" onClick={() => void generate()}>Generate plan</Button>
          </div>
        }
      >
        {plans.length === 0 ? (
          <Empty>No allocation plans generated yet.</Empty>
        ) : (
          <TableWrap>
            <table>
              <thead>
                <tr>
                  <th>Plan ID</th>
                  <th>Mode</th>
                  <th>Status</th>
                  <th>Allocated (L)</th>
                  <th>Unmet (L)</th>
                  <th>Est. Cost</th>
                  <th>Approval</th>
                </tr>
              </thead>
              <tbody>
                {plans.map((p) => (
                  <tr key={p.id}>
                    <td><code>{p.id.slice(0, 8)}</code></td>
                    <td>{p.transfer_mode}</td>
                    <td><strong>{p.status}</strong></td>
                    <td>{p.total_allocated_litres.toFixed(1)}</td>
                    <td>{p.total_unmet_demand_litres.toFixed(1)}</td>
                    <td>{p.estimated_total_cost.toFixed(2)}</td>
                    <td>
                      {p.status === 'PENDING_APPROVAL' ? (
                        <div style={{ display: 'flex', gap: '0.35rem' }}>
                          <Button variant="primary" onClick={() => void decide(p.id, true)}>Approve</Button>
                          <Button onClick={() => void decide(p.id, false)}>Reject</Button>
                        </div>
                      ) : 'Decided'}
                    </td>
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
