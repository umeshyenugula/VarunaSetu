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
import GeospatialAnalytics from './pages/GeospatialAnalytics';
import Landing from './pages/Landing';
import Ledger from './pages/Ledger';
import MapView from './pages/MapView';
import MLIntelligence from './pages/MLIntelligence';
import Overview from './pages/Overview';
import RainwaterBank from './pages/RainwaterBank';
import Readings from './pages/Readings';
import Sensors from './pages/Sensors';
import Sim3DDashboard from './pages/Sim3DDashboard';
import VarunaV2Core from './pages/VarunaV2Core';
import WaterIntelligence from './pages/WaterIntelligence';
import { buildHash, useRoute } from './router';
import { NAV, type NavRoute, type RouteId } from './routes';
import { backend } from './simulator/api';
import Simulator from './simulator/Simulator';
import { Banner, Button, LinkButton, PageHeader, Skeleton } from './ui';

export default function App() {
  const { segments } = useRoute();
  const head = segments[0] === 'operations' ? 'overview' : segments[0]; // old bookmark
  // The root hash (#/) is the landing page; anything unrecognised still falls back to the story.
  const route = (segments.length === 0 ? 'home' : NAV.find((r) => r.id === head)?.id ?? 'story') as RouteId | 'home';
  const current = NAV.find((r) => r.id === route) as NavRoute;
  const groups = [...new Set(NAV.map((r) => r.group))];
  const monitoring = current?.group === 'Monitoring';
  const data = useLiveData(monitoring ? route : null);

  useEffect(() => { document.title = route === 'home' ? 'VarunaSetu · Urban water verification' : `${current.title} · VarunaSetu`; }, [current?.title, route]);
  // The docs used to be a dashboard screen (#/docs/...). They are a page of their own now, so old links move over.
  useEffect(() => { if (head === 'docs') window.location.replace(`${docsUrl()}#/${segments.slice(1).join('/')}`); }, [head, segments]);

  return (
    <div className="shell">
      <aside className="sidebar">
        <div className="brand">
          <a href={buildHash([])} aria-label="VarunaSetu, home"><Wordmark className="wordmark" /></a>
          <span>Urban water verification</span>
        </div>
        <nav aria-label="Screens">
          {groups.map((group) => (
            <div className="nav-group" key={group}>
              <div className="nav-title">{group}</div>
              {NAV.filter((r) => r.group === group).map((r) => {
                const on = r.id === route;
                return (
                  <a key={r.id} href={buildHash([r.id])} className={on ? 'on' : ''} aria-current={on ? 'page' : undefined}>
                    <span className="nav-idx" aria-hidden="true">{r.index}</span>{r.label}
                  </a>
                );
              })}
            </div>
          ))}
        </nav>
        <div className="sidebar-action">
          <div className="nav-title">Documentation</div>
          <p>Preamble, how it works, constitution and the full reference, on a page of their own.</p>
          <a className="btn" href={docsUrl()}>Open documentation →</a>
        </div>
        <ApiStatus />
      </aside>

      <main className={`main${route === 'home' ? ' main-landing' : ''}`} key={route as string}>
        {route === 'home' ? <Landing /> : (
          <>
            <PageHeader
              title={current.title}
              description={current.description}
              kicker={{ index: current.index, group: current.group }}
              actions={
                <div style={{ display: 'flex', gap: '0.5rem', flexWrap: 'wrap' }}>
                  {monitoring && <Button onClick={data.refresh} disabled={data.loading}>{data.loading ? 'Loading…' : 'Refresh'}</Button>}
                  <LinkButton variant="primary" href={`http://localhost:8091/?dashboard=${encodeURIComponent(window.location.origin)}`}>Open 3D Simulator ↗</LinkButton>
                  <LinkButton href={simulatorUrl()}>Open Simulator ↗</LinkButton>
                </div>
              }
            />
            {route === 'story' ? <Simulator /> : monitoring ? <Monitoring data={data}>{screen(route, data)}</Monitoring> : platformScreen(route)}
          </>
        )}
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
    case 'water-intel': return <WaterIntelligence />;
    case 'ml-intel': return <MLIntelligence />;
    case 'geo-analytics': return <GeospatialAnalytics />;
    case 'v2-proof': return <VarunaV2Core />;
    case 'bank': return <RainwaterBank />;
    case 'allocation': return <AllocationExplorer />;
    case 'credits': return <CreditExplorer />;
    case 'twin': return <DigitalTwin />;
    case 'city': return <CityIntelligence />;
    case 'sim3d': return <Sim3DDashboard />;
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
