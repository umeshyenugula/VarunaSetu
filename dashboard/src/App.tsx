import { useEffect, useState, type ReactNode } from 'react';
import Wordmark from './brand/Wordmark';
import { apiBase, docsUrl, simulatorUrl } from './config';
import { useLiveData, type LiveData } from './hooks';
import Accounting from './pages/Accounting';
import AllocationExplorer from './pages/AllocationExplorer';
import Buildings from './pages/Buildings';
import CityIntelligence from './pages/CityIntelligence';
import CreditExplorer from './pages/CreditExplorer';
import DigitalTwin from './pages/DigitalTwin';
import Escrows from './pages/Escrows';
import Ledger from './pages/Ledger';
import MapView from './pages/MapView';
import Overview from './pages/Overview';
import RainwaterBank from './pages/RainwaterBank';
import Readings from './pages/Readings';
import Sensors from './pages/Sensors';
import { buildHash, useRoute } from './router';
import { backend } from './simulator/api';
import Simulator from './simulator/Simulator';
import { Banner, Button, LinkButton, PageHeader, Skeleton } from './ui';

type RouteId = 'story' | 'overview' | 'map' | 'readings' | 'escrows' | 'ledger' | 'buildings' | 'accounting' | 'sensors' | 'bank' | 'allocation' | 'credits' | 'twin' | 'city';
interface Route { id: RouteId; label: string; group: string; title: string; description: string }

const ROUTES: Route[] = [
  { id: 'story', label: 'Story', group: 'Simulation', title: 'Story simulation', description: 'Run a rainfall scenario end to end and watch the backend verify it, step by step.' },
  { id: 'overview', label: 'Overview', group: 'Monitoring', title: 'Overview', description: 'System health at a glance, calculated by the backend.' },
  { id: 'map', label: 'Map', group: 'Monitoring', title: 'Map', description: 'H3 cells coloured by their verification state.' },
  { id: 'readings', label: 'Readings', group: 'Monitoring', title: 'Readings', description: 'Every telemetry reading with the verdict the backend reached.' },
  { id: 'escrows', label: 'Escrows', group: 'Monitoring', title: 'Escrows', description: 'Readings held back until neighbours or radar corroborate them.' },
  { id: 'ledger', label: 'Ledger', group: 'Monitoring', title: 'Audit ledger', description: 'Tamper-evident record of every decision.' },
  { id: 'buildings', label: 'Buildings & Sources', group: 'Building Ops', title: 'Building management', description: 'Register buildings, water sources, and calibrated storage tanks.' },
  { id: 'accounting', label: 'Water Accounting', group: 'Building Ops', title: 'Building water account', description: 'Reconcile inflows, consumption, storage changes, and unexplained differences.' },
  { id: 'sensors', label: 'Sensor Health', group: 'Building Ops', title: 'Sensor health & maintenance', description: 'Device connectivity, drift warnings, calibration status, and revocation.' },
  { id: 'bank', label: 'Rainwater Bank', group: 'Rainwater Bank', title: 'Operational Rainwater Bank', description: 'Eligible surplus discovery, demand matching, and evidence-backed settlements.' },
  { id: 'allocation', label: 'Allocation', group: 'Rainwater Bank', title: 'Spatial-graph allocation', description: 'Separate tanker routing and hydraulic overflow feasibility with manual approval.' },
  { id: 'credits', label: 'Water Credits', group: 'Rainwater Bank', title: 'Verifiable water credit ledger', description: 'Evidence-backed, hash-chained incentive ledger separate from telemetry audit.' },
  { id: 'twin', label: 'Digital Twin', group: 'City & Twin', title: 'Urban water digital twin', description: 'Run 14+ configurable water-stress and fault scenarios with ground-truth evaluation.' },
  { id: 'city', label: 'City Intelligence', group: 'City & Twin', title: 'City water intelligence', description: 'Privacy-safe H3 spatial aggregation across participating buildings.' },
];

export default function App() {
  const { segments } = useRoute();
  const head = segments[0] === 'operations' ? 'overview' : segments[0]; // old bookmark
  const route = (ROUTES.find((r) => r.id === head)?.id ?? 'story') as RouteId;
  const current = ROUTES.find((r) => r.id === route) as Route;
  const groups = [...new Set(ROUTES.map((r) => r.group))];
  const monitoring = current.group === 'Monitoring';
  const data = useLiveData(monitoring ? route : null);

  useEffect(() => { document.title = `${current.title} · VarunaSetu`; }, [current.title]);
  // The docs used to be a dashboard screen (#/docs/...). They are a page of their own now, so old links move over.
  useEffect(() => { if (head === 'docs') window.location.replace(`${docsUrl()}#/${segments.slice(1).join('/')}`); }, [head, segments]);

  return (
    <div className="shell">
      <aside className="sidebar">
        <div className="brand">
          <a href={buildHash(['story'])} aria-label="VarunaSetu, home"><Wordmark className="wordmark" /></a>
          <span>Urban water verification</span>
        </div>
        <nav aria-label="Screens">
          {groups.map((group) => (
            <div className="nav-group" key={group}>
              <div className="nav-title">{group}</div>
              {ROUTES.filter((r) => r.group === group).map((r) => {
                const on = r.id === route;
                return <a key={r.id} href={buildHash([r.id])} className={on ? 'on' : ''} aria-current={on ? 'page' : undefined}>{r.label}</a>;
              })}
            </div>
          ))}
        </nav>
        <div className="sidebar-action">
          <div className="nav-title">City simulator</div>
          <p>Virtual Hyderabad on port 8090: scenarios, attacks and scoreboard.</p>
          <LinkButton href={simulatorUrl()} variant="primary">Open simulator ↗</LinkButton>
        </div>
        <div className="sidebar-action">
          <div className="nav-title">Documentation</div>
          <p>Preamble, how it works, constitution and the full reference, on a page of their own.</p>
          <a className="btn" href={docsUrl()}>Open documentation →</a>
        </div>
        <ApiStatus />
      </aside>

      <main className="main" key={route}>
        <PageHeader
          title={current.title}
          description={current.description}
          actions={monitoring
            ? <Button onClick={data.refresh} disabled={data.loading}>{data.loading ? 'Loading…' : 'Refresh'}</Button>
            : <LinkButton href={simulatorUrl()} variant="primary">Open city simulator ↗</LinkButton>}
        />
        {route === 'story' ? <Simulator /> : monitoring ? <Monitoring data={data}>{screen(route, data)}</Monitoring> : platformScreen(route)}
      </main>
    </div>
  );
}

function screen(route: RouteId, data: LiveData): ReactNode {
  switch (route) {
    case 'overview': return <Overview data={data} />;
    case 'map': return <MapView data={data} />;
    case 'readings': return <Readings data={data} />;
    case 'escrows': return <Escrows data={data} />;
    case 'ledger': return <Ledger data={data} />;
    default: return null;
  }
}

function platformScreen(route: RouteId): ReactNode {
  switch (route) {
    case 'buildings': return <Buildings />;
    case 'accounting': return <Accounting />;
    case 'sensors': return <Sensors />;
    case 'bank': return <RainwaterBank />;
    case 'allocation': return <AllocationExplorer />;
    case 'credits': return <CreditExplorer />;
    case 'twin': return <DigitalTwin />;
    case 'city': return <CityIntelligence />;
    default: return null;
  }
}

/** Same loading and error treatment on every monitoring screen. */
function Monitoring({ data, children }: { data: LiveData; children: ReactNode }) {
  return (
    <>
      {data.error && <Banner tone="error">Live data unavailable: {data.error}. Start the backend on port 8080 and press Refresh.</Banner>}
      {data.loading && !data.error && (
        <div style={{ animation: 'fadeIn 250ms ease both' }}>
          <Skeleton variant="card" />
          <Skeleton variant="row" count={3} />
        </div>
      )}
      {children}
    </>
  );
}

function ApiStatus() {
  const [state, setState] = useState<'checking' | 'up' | 'down'>('checking');
  useEffect(() => {
    let on = true;
    backend.health().then(() => on && setState('up')).catch(() => on && setState('down'));
    return () => { on = false; };
  }, []);
  const base = apiBase();
  const target = base.startsWith('/') ? import.meta.env.VITE_PROXY_TARGET || 'http://localhost:8080' : base;
  return (
    <div className="api-status" title="Where API requests are sent">
      <div className="nav-title">Backend API</div>
      <div className={`status ${state}`}><i />{state === 'up' ? 'Connected' : state === 'down' ? 'Unreachable' : 'Checking…'}</div>
      <code>{target}</code>
    </div>
  );
}
