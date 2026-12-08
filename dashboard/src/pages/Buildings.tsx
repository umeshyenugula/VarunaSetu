import { useEffect, useRef, useState } from 'react';
import { platformApi, type PlatformBuilding, type TankItem, type WaterSource, type WISResult } from '../api/platformClient';
import { Banner, Button, Card, Empty, Metric, TableWrap } from '../ui';

export default function Buildings() {
  const [buildings, setBuildings] = useState<PlatformBuilding[]>([]);
  const [selected, setSelected] = useState<PlatformBuilding | null>(null);
  const [sources, setSources] = useState<WaterSource[]>([]);
  const [tanks, setTanks] = useState<TankItem[]>([]);
  const [wis, setWis] = useState<WISResult | null>(null);
  const [inspecting, setInspecting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const inspectorRef = useRef<HTMLDivElement | null>(null);

  const [extId, setExtId] = useState('');
  const [name, setName] = useState('');
  const [category, setCategory] = useState('residential_apartment');
  const [capL, setCapL] = useState('20000');

  async function load() {
    setLoading(true);
    setError(null);
    try {
      const res = await platformApi.listBuildings();
      setBuildings(res.items ?? []);
      if (res.items?.length && !selected) {
        selectBuilding(res.items[0]);
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load buildings');
    } finally {
      setLoading(false);
    }
  }

  async function selectBuilding(b: PlatformBuilding, scrollToPanel = false) {
    setSelected(b);
    setInspecting(true);
    if (scrollToPanel) {
      inspectorRef.current?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    }
    try {
      const [sRes, tRes, wRes] = await Promise.all([
        platformApi.listSources(b.id),
        platformApi.listTanks(b.id),
        platformApi.getBuildingWIS(b.id).catch(() => null),
      ]);
      setSources(sRes.items ?? []);
      setTanks(tRes.items ?? []);
      setWis(wRes);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to inspect building');
      setSources([]);
      setTanks([]);
      setWis(null);
    } finally {
      setInspecting(false);
    }
  }

  async function handleCreate(e: React.FormEvent) {
    e.preventDefault();
    if (!extId.trim()) return;
    setError(null);
    try {
      const created = await platformApi.createBuilding({
        external_id: extId.trim(),
        name: name.trim() || extId.trim(),
        category,
        capacity_litres: Number(capL) || 10000,
        roof_area_m2: 250,
        runoff_coeff: 0.85,
      });
      setExtId('');
      setName('');
      await load();
      await selectBuilding(created);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not register building');
    }
  }

  async function seed100() {
    setError(null);
    setLoading(true);
    try {
      await platformApi.seedDemo100();
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not seed 100 demo buildings');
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
      <Banner tone="info">
        <strong>How Building Ops Works:</strong> (1) Register buildings with H3 spatial cells &amp; roof geometry → (2) Attach 4 water sources (Municipal, Borewell, Tanker, Rainwater) &amp; calibrated tanks → (3) Verify signed telemetry → (4) Reconcile S_opening + I = S_closing + O + D → (5) Compute Water Independence Score (WIS).
      </Banner>
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))', gap: '1rem' }}>
        <Metric label="Registered buildings" value={buildings.length} />
        <Metric label="Selected sources" value={sources.length} hint={selected?.name ?? 'Select a building'} />
        <Metric label="Selected tanks" value={tanks.length} />
      </div>

      <Card title="Register building" note="Creates a building record in the VarunaSetu registry.">
        <form onSubmit={handleCreate} style={{ display: 'flex', flexWrap: 'wrap', gap: '0.75rem', alignItems: 'end' }}>
          <label style={{ display: 'grid', gap: '0.25rem', fontSize: '0.85rem' }}>
            <span>External ID</span>
            <input value={extId} onChange={(e) => setExtId(e.target.value)} placeholder="HYD-BLDG-01" required />
          </label>
          <label style={{ display: 'grid', gap: '0.25rem', fontSize: '0.85rem' }}>
            <span>Name</span>
            <input value={name} onChange={(e) => setName(e.target.value)} placeholder="Green Meadows" />
          </label>
          <label style={{ display: 'grid', gap: '0.25rem', fontSize: '0.85rem' }}>
            <span>Category</span>
            <select value={category} onChange={(e) => setCategory(e.target.value)}>
              <option value="residential_apartment">Residential Apartment</option>
              <option value="individual_residential">Individual Residential</option>
              <option value="commercial">Commercial</option>
              <option value="educational">Educational</option>
              <option value="industrial">Industrial</option>
              <option value="government">Government</option>
              <option value="other">Other</option>
            </select>
          </label>
          <label style={{ display: 'grid', gap: '0.25rem', fontSize: '0.85rem' }}>
            <span>Capacity (L)</span>
            <input type="number" value={capL} onChange={(e) => setCapL(e.target.value)} min={0} />
          </label>
          <Button type="submit" variant="primary">Register</Button>
        </form>
      </Card>

      {selected && (
        <div ref={inspectorRef}>
          <Card
            title={`Infrastructure & Scores · ${selected.name}`}
            note="Persisted water sources, calibrated storage tanks, and Water Independence Score (WIS)."
            actions={<Button onClick={() => void platformApi.recalcWIS(selected.id).then(setWis)} disabled={inspecting}>{inspecting ? 'Loading…' : 'Recalculate WIS'}</Button>}
          >
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(260px, 1fr))', gap: '1rem' }}>
              <div>
                <h3>Water Sources ({sources.length})</h3>
                {sources.length === 0 ? <Empty>No sources registered.</Empty> : (
                  <ul>{sources.map((s) => <li key={s.id}><strong>{s.source_type}</strong> — {s.name} ({s.measurement_boundary})</li>)}</ul>
                )}
              </div>
              <div>
                <h3>Storage Tanks ({tanks.length})</h3>
                {tanks.length === 0 ? <Empty>No tanks registered.</Empty> : (
                  <ul>{tanks.map((t) => <li key={t.id}><strong>{t.name}</strong> ({t.category}, {t.geometry_type}) — {t.capacity_litres.toLocaleString()} L</li>)}</ul>
                )}
              </div>
            </div>
            {wis ? (
              <div style={{ marginTop: '1rem', paddingTop: '1rem', borderTop: '1px solid var(--border, #e2e8f0)' }}>
                <h3>Water Independence Score: {wis.overall_score} / 100 ({wis.status})</h3>
                <p style={{ fontSize: '0.85rem' }}>Model: <code>{wis.model_version}</code> · Confidence: {Math.round(wis.confidence_level * 100)}% · Storage resilience: {wis.storage_resilience_days} days</p>
                <TableWrap>
                  <table>
                    <thead><tr><th>Component</th><th>Normalized</th><th>Weight</th><th>Weighted</th><th>Notes</th></tr></thead>
                    <tbody>
                      {wis.components.map((c) => (
                        <tr key={c.component_key}><td>{c.label}</td><td>{c.normalized_score}</td><td>{c.weight}</td><td>{c.weighted_contribution}</td><td>{c.notes}</td></tr>
                      ))}
                    </tbody>
                  </table>
                </TableWrap>
              </div>
            ) : (
              <div style={{ marginTop: '1rem' }}>
                <Empty>No WIS score computed yet. Click "Recalculate WIS" to compute and persist.</Empty>
              </div>
            )}
          </Card>
        </div>
      )}

      <Card title="Building registry" actions={<div style={{ display: 'flex', gap: '0.5rem' }}><Button variant="primary" onClick={() => void seed100()} disabled={loading}>Seed 100 Demo Buildings</Button><Button onClick={() => void load()} disabled={loading}>Refresh</Button></div>}>
        {buildings.length === 0 ? (
          <Empty>No buildings registered yet. Register a building above or via <code>POST /api/v1/buildings</code>.</Empty>
        ) : (
          <TableWrap>
            <table>
              <thead>
                <tr>
                  <th>External ID</th>
                  <th>Name</th>
                  <th>Category</th>
                  <th>H3 Cell</th>
                  <th>Capacity (L)</th>
                  <th>Action</th>
                </tr>
              </thead>
              <tbody>
                {buildings.map((b) => (
                  <tr key={b.id} style={{ background: selected?.id === b.id ? 'var(--accent-wash, #eff6ff)' : undefined }}>
                    <td><code>{b.external_id}</code></td>
                    <td>{b.name}</td>
                    <td>{b.category}</td>
                    <td><code>{b.h3_index || '—'}</code></td>
                    <td>{b.capacity_litres.toLocaleString()}</td>
                    <td><Button variant={selected?.id === b.id ? 'primary' : 'default'} onClick={() => void selectBuilding(b, true)}>{selected?.id === b.id ? 'Inspecting' : 'Inspect'}</Button></td>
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
