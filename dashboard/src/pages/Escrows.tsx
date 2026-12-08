import type { LiveData } from '../hooks';
import { useCountdown } from '../hooks';
import { fmt, shortId } from '../format';
import type { EscrowRecord } from '../types';
import { Badge, Card, Empty, StatStrip, TableWrap } from '../ui';

function Remaining({ escrow }: { escrow: EscrowRecord }) {
  const left = useCountdown(escrow.expiresAt);
  if (escrow.state !== 'PENDING') return <>—</>;
  const total = Date.parse(escrow.expiresAt) - Date.parse(escrow.createdAt);
  const elapsed = Date.now() - Date.parse(escrow.createdAt);
  const frac = Number.isFinite(total) && total > 0 ? Math.min(1, Math.max(0, elapsed / total)) : 1;
  const low = frac > 0.75;
  return (
    <div className="meter">
      <b>{left}</b>
      <div className={`meter-bar${low ? ' low' : ''}`}><i style={{ width: `${Math.round(frac * 100)}%` }} /></div>
    </div>
  );
}

export default function Escrows({ data }: { data: LiveData }) {
  const rows = data.escrows;
  const pending = rows.filter((e) => e.state === 'PENDING').length;
  const corroborated = rows.filter((e) => e.state === 'CORROBORATED').length;
  const expired = rows.filter((e) => e.state === 'EXPIRED_QUARANTINED').length;
  return (
    <>
      {rows.length > 0 && (
        <StatStrip items={[
          { k: 'Pending', v: pending },
          { k: 'Corroborated', v: corroborated },
          { k: 'Expired', v: expired },
          { k: 'Total records', v: rows.length },
        ]} />
      )}
      <Card title="Escrow records" note="Held readings wait for corroboration. Time remaining counts down to each stored expiry." flush>
        {rows.length ? (
          <TableWrap><table aria-label="Escrow records"><thead><tr><th>Escrow</th><th>Device</th><th>H3 cell</th><th>State</th><th>Created</th><th>Expires</th><th>Remaining</th><th>Corroborated</th></tr></thead><tbody>
            {rows.map((e) => (
              <tr key={e.id}><td className="mono" title={e.id}>{shortId(e.id)}</td><td className="mono">{e.deviceId}</td><td className="mono">{e.h3Index}</td><td><Badge state={e.state} /></td>
              <td>{fmt(e.createdAt)}</td><td>{fmt(e.expiresAt)}</td><td><Remaining escrow={e} /></td><td>{fmt(e.corroboratedAt)}</td></tr>
            ))}
          </tbody></table></TableWrap>
        ) : <Empty>No escrow records returned.</Empty>}
      </Card>
    </>
  );
}
