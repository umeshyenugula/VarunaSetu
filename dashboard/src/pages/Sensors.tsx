import { useEffect, useState } from 'react';
import { platformApi, type DeviceHealth } from '../api/platformClient';
import { Banner, Button, Card, Empty, StatStrip, TableWrap } from '../ui';

const STATUS_TONE: Record<string, string> = {
  HEALTHY: 'accept', DEGRADED: 'escrow', OFFLINE: 'quarantine',
  CALIBRATION_REQUIRED: 'escrow', REVOKED: 'quarantine',
};

function Battery({ pct }: { pct?: number }) {
  if (pct === undefined) return <>Unavailable</>;
  const tone = pct > 50 ? 'var(--accept)' : pct > 20 ? 'var(--escrow)' : 'var(--quarantine)';
  return (
    <div className="meter">
      <b>{pct}%</b>
      <div className="meter-bar"><i style={{ width: `${pct}%`, background: tone }} /></div>
    </div>
  );
}

export default function Sensors() {
  const [healthList, setHealthList] = useState<DeviceHealth[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  async function load() {
    setLoading(true);
    setError(null);
    try {
      const res = await platformApi.listDevices();
      const health = await Promise.all(
        (res.items ?? []).map((d) => platformApi.getDeviceHealth(d.id).catch(() => null)),
      );
      setHealthList(health.filter((x): x is DeviceHealth => x !== null));
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load sensor inventory');
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    void load();
  }, []);

  return (
    <div style={{ display: 'grid', gap: '1.25rem' }}>
      {error && <Banner tone="error">{error}</Banner>}
      {healthList.length > 0 && (
        <StatStrip items={[
          { k: 'Devices', v: healthList.length },
          { k: 'Healthy', v: healthList.filter((h) => h.health_status === 'HEALTHY').length },
          { k: 'Degraded', v: healthList.filter((h) => h.health_status === 'DEGRADED').length },
          { k: 'Offline', v: healthList.filter((h) => h.health_status === 'OFFLINE').length },
          { k: 'Calibration due', v: healthList.filter((h) => h.health_status === 'CALIBRATION_REQUIRED').length },
        ]} />
      )}
      <Card
        title="Sensor health & calibration"
        note="Classifies enrolled devices into HEALTHY, DEGRADED, OFFLINE, CALIBRATION_REQUIRED, REVOKED, or UNKNOWN without fabricating missing battery values."
        actions={<Button onClick={() => void load()} disabled={loading}>Refresh</Button>}
      >
        {healthList.length === 0 ? (
          <Empty>No enrolled devices found in the platform registry.</Empty>
        ) : (
          <TableWrap>
            <table>
              <thead>
                <tr>
                  <th>Device ID</th>
                  <th>Status</th>
                  <th>Last Seen</th>
                  <th>Battery</th>
                  <th>Drift Score</th>
                  <th>Missing Readings</th>
                  <th>Invalid Sigs</th>
                </tr>
              </thead>
              <tbody>
                {healthList.map((h) => (
                  <tr key={h.device_id}>
                    <td><code>{h.device_id}</code></td>
                    <td><span className={`badge ${STATUS_TONE[h.health_status] ?? ''}`}>{h.health_status}</span></td>
                    <td>{h.last_seen_at ? new Date(h.last_seen_at).toLocaleString() : 'Never'}</td>
                    <td><Battery pct={h.battery_pct} /></td>
                    <td>{h.drift_score !== undefined ? h.drift_score.toFixed(3) : '—'}</td>
                    <td>{h.missing_reading_count}</td>
                    <td>{h.invalid_signature_count}</td>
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
