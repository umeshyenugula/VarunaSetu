import type { LiveData } from '../hooks';
import { fmt } from '../format';
import { Badge, Card, Empty, Metric, TableWrap } from '../ui';

/** Readings per hour over the last 24 buckets, newest last — the shape of incoming telemetry. */
function hourlySeries(timestamps: string[]): number[] {
  const buckets = new Array<number>(24).fill(0);
  const now = Date.now();
  for (const t of timestamps) {
    const ms = Date.parse(t);
    if (Number.isNaN(ms)) continue;
    const hoursAgo = Math.floor((now - ms) / 3_600_000);
    if (hoursAgo >= 0 && hoursAgo < 24) buckets[23 - hoursAgo]++;
  }
  return buckets;
}

export default function Overview({ data }: { data: LiveData }) {
  const { analytics, cells, readings, escrows } = data;
  const total = analytics?.totalReadings ?? 0;
  const parts = [
    { key: 'accept', label: 'Accepted', n: analytics?.accepted ?? 0 },
    { key: 'escrow', label: 'Escrow', n: analytics?.provisional ?? 0 },
    { key: 'quarantine', label: 'Quarantined', n: analytics?.quarantined ?? 0 },
  ];
  const pending = escrows.filter((e) => e.state === 'PENDING').length;
  const corroboration = escrows.filter((e) => e.state === 'CORROBORATED').length;
  const spark = hourlySeries(readings.map((r) => r.timestamp));
  const maxCell = Math.max(0, ...cells.map((c) => c.readings));

  return (
    <>
      <Card title="System analytics" note="Calculated by the backend from persisted telemetry and escrow records." actions={<span className="tag">LIVE DATABASE</span>}>
        <div className="metrics">
          <Metric label="Total telemetry readings" value={analytics?.totalReadings ?? '—'} spark={spark.some((n) => n > 0) ? spark : undefined} />
          <Metric label="Accepted" value={analytics?.accepted ?? '—'} accent />
          <Metric label="Provisional" value={analytics?.provisional ?? '—'} />
          <Metric label="Quarantined" value={analytics?.quarantined ?? '—'} />
          <Metric label="Escrow resolution rate" value={analytics?.escrowResolutionRate == null ? '—' : Math.round(analytics.escrowResolutionRate * 100)} unit="%" />
          <Metric label="Active devices" value={analytics?.activeDevices ?? '—'} />
          <Metric label="Spatial cells" value={cells.length} hint="H3 grid coverage" />
          <Metric label="Open escrows" value={pending} hint={`${corroboration} corroborated to date`} />
        </div>
      </Card>

      <div className="grid two">
        <Card title="Decision mix" note="Share of all readings by verdict.">
          {total > 0 ? (
            <>
              <div className="bar" role="img" aria-label="Decision mix">
                {parts.map((p) => p.n > 0 && <span key={p.key} className={p.key} style={{ width: `${(p.n / total) * 100}%` }} />)}
              </div>
              <ul className="legend">
                {parts.map((p) => <li key={p.key}><i className={p.key} />{p.label}<b>{p.n}</b><span>{Math.round((p.n / total) * 100)}%</span></li>)}
              </ul>
            </>
          ) : <Empty>No readings yet. Run a story to create some.</Empty>}
        </Card>

        <Card title="Latest readings" note="Most recent five. Full list on the Readings screen." flush>
          {readings.length ? (
            <TableWrap><table aria-label="Latest readings"><thead><tr><th>Device</th><th>Time</th><th>Decision</th></tr></thead><tbody>
              {[...readings].sort((a, b) => b.timestamp.localeCompare(a.timestamp)).slice(0, 5).map((r) => (
                <tr key={r.id}><td className="mono">{r.deviceId}</td><td>{fmt(r.timestamp)}</td><td><Badge state={r.decision} /></td></tr>
              ))}
            </tbody></table></TableWrap>
          ) : <Empty>No readings returned.</Empty>}
        </Card>
      </div>

      {cells.length > 0 && (
        <Card title="Spatial cells" note="H3 cells carrying verified readings; bar length is the reading count." flush>
          <TableWrap><table aria-label="Cells by reading count"><thead><tr><th>H3 cell</th><th>State</th><th>Readings</th><th>Distribution</th></tr></thead><tbody>
            {[...cells].sort((a, b) => b.readings - a.readings).map((c) => (
              <tr key={c.h3Index}>
                <td className="mono">{c.h3Index}</td>
                <td><Badge state={c.state} /></td>
                <td>{c.readings}</td>
                <td style={{ width: '40%' }}>
                  <div className="meter-bar" style={{ background: 'var(--line)' }}>
                    <i style={{ position: 'absolute', inset: 0, background: 'var(--accent)', width: `${maxCell ? Math.max(2, (c.readings / maxCell) * 100) : 0}%` }} />
                  </div>
                </td>
              </tr>
            ))}
          </tbody></table></TableWrap>
        </Card>
      )}
    </>
  );
}
