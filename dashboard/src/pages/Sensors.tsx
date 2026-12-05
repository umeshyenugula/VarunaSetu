import { useEffect, useState } from 'react';
import { platformApi, type DeviceHealth } from '../api/platformClient';
import { Banner, Button, Card, Empty, TableWrap } from '../ui';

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
                    <td><strong>{h.health_status}</strong></td>
                    <td>{h.last_seen_at ? new Date(h.last_seen_at).toLocaleString() : 'Never'}</td>
                    <td>{h.battery_pct !== undefined ? `${h.battery_pct}%` : 'Unavailable'}</td>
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
