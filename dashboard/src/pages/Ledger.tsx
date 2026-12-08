import type { LiveData } from '../hooks';
import { fmt, shortId } from '../format';
import { Card, Empty, StatStrip, TableWrap } from '../ui';

const CHECKPOINT_TONE: Record<string, string> = { valid: 'accept', invalid: 'quarantine', none: '', unknown: '' };

export default function Ledger({ data }: { data: LiveData }) {
  const rows = data.ledger;
  const valid = rows.filter((e) => e.checkpointSignatureStatus === 'valid').length;
  const invalid = rows.filter((e) => e.checkpointSignatureStatus === 'invalid').length;
  const checkpoints = new Set(rows.map((e) => e.checkpointSeq).filter((s) => s != null)).size;
  return (
    <>
      {rows.length > 0 && (
        <StatStrip items={[
          { k: 'Chained entries', v: rows.length },
          { k: 'First seq', v: rows[0]?.seq ?? '—' },
          { k: 'Latest seq', v: rows[rows.length - 1]?.seq ?? '—' },
          { k: 'Checkpoints', v: checkpoints },
          { k: 'Signatures valid', v: valid, unit: invalid ? `/${invalid} flagged` : '' },
        ]} />
      )}
      {rows.length > 0 && (
        <Card title="Hash chain" note="Each entry commits to the hash of the one before it. Sequence shown left to right." flush>
          <div className="chain">
            {rows.slice(-24).map((e) => (
              <span className="link" key={e.seq} title={`hash ${e.hash}`}>
                <i />seq <b>{e.seq}</b>
              </span>
            ))}
          </div>
        </Card>
      )}
      <Card title="Audit ledger" note="Hash-chained entries from the backend. Hashes are shortened here; hover to see the full value." flush>
        {rows.length ? (
          <TableWrap><table aria-label="Audit ledger entries"><thead><tr><th>Seq</th><th>Event reference</th><th>Previous hash</th><th>Current hash</th><th>Timestamp</th><th>Checkpoint</th></tr></thead><tbody>
            {rows.map((e) => <tr key={e.seq}><td>{e.seq}</td><td className="mono">{e.eventRef}</td><td className="mono" title={e.prevHash}>{shortId(e.prevHash, 16)}</td><td className="mono" title={e.hash}>{shortId(e.hash, 16)}</td><td>{fmt(e.timestamp)}</td><td><span className={`badge ${CHECKPOINT_TONE[e.checkpointSignatureStatus] ?? ''}`}>{e.checkpointSignatureStatus}{e.checkpointSeq != null ? ` · #${e.checkpointSeq}` : ''}</span></td></tr>)}
          </tbody></table></TableWrap>
        ) : <Empty>No audit ledger entries are available from the backend.</Empty>}
      </Card>
    </>
  );
}
