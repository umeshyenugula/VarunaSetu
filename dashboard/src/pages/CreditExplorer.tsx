import { useEffect, useState } from 'react';
import { platformApi, type CreditTransaction } from '../api/platformClient';
import { Banner, Button, Card, Empty, Metric, TableWrap } from '../ui';

const STATE_TONE: Record<string, string> = { ISSUED: 'accept', PENDING: 'escrow', BURNED: 'quarantine', RETIRED: 'quarantine', ACTIVE: 'accept' };

export default function CreditExplorer() {
  const [txs, setTxs] = useState<CreditTransaction[]>([]);
  const [disclaimer, setDisclaimer] = useState('');
  const [verifyRes, setVerifyRes] = useState<{ valid: boolean; tx_count: number } | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function load() {
    setError(null);
    try {
      const res = await platformApi.listCreditTxs();
      setTxs(res.items ?? []);
      setDisclaimer(res.disclaimer ?? '');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load water credit ledger');
    }
  }

  async function verify() {
    setError(null);
    try {
      setVerifyRes(await platformApi.verifyCreditLedger());
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Verification failed');
    }
  }

  useEffect(() => {
    void load();
  }, []);

  return (
    <div style={{ display: 'grid', gap: '1.25rem' }}>
      {error && <Banner tone="error">{error}</Banner>}
      {disclaimer && <Banner tone="info">{disclaimer}</Banner>}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(160px, 1fr))', gap: '1rem' }}>
        <Metric label="Credit transactions" value={txs.length} accent />
        <Metric label="Ledger integrity" value={verifyRes ? (verifyRes.valid ? 'VERIFIED' : 'INVALID') : 'Unchecked'} accent={verifyRes?.valid === true} />
      </div>
      <Card
        title="Verifiable Water Credit Ledger"
        note="Strictly separate from the telemetry audit ledger. Append-only SHA-256 hash-chained credit movements."
        actions={
          <div style={{ display: 'flex', gap: '0.5rem' }}>
            <Button onClick={() => void load()}>Refresh</Button>
            <Button variant="primary" onClick={() => void verify()}>Verify hash chain</Button>
            <a className="btn" href="#/sim3d?mode=credits">Simulate in 3D →</a>
          </div>
        }
      >
        {txs.length === 0 ? (
          <Empty>No water credit transactions recorded yet.</Empty>
        ) : (
          <TableWrap>
            <table>
              <thead>
                <tr>
                  <th>Seq</th>
                  <th>Type</th>
                  <th>From</th>
                  <th>To</th>
                  <th>Quantity</th>
                  <th>State</th>
                  <th>Evidence Ref</th>
                  <th>Hash</th>
                </tr>
              </thead>
              <tbody>
                {txs.map((tx) => (
                  <tr key={tx.id}>
                    <td>{tx.seq}</td>
                    <td><strong>{tx.tx_type}</strong></td>
                    <td><code>{tx.source_account_id}</code></td>
                    <td><code>{tx.destination_account_id}</code></td>
                    <td>{tx.quantity} {tx.unit}</td>
                    <td><span className={`badge ${STATE_TONE[tx.credit_state] ?? ''}`}>{tx.credit_state}</span></td>
                    <td><code>{tx.evidence_ref}</code></td>
                    <td><code>{tx.tx_hash.slice(0, 12)}…</code></td>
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
