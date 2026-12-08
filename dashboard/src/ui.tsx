import { type ReactNode } from 'react';

/** Every screen starts with the same masthead: kicker, title, one-line purpose, optional actions. */
export function PageHeader({ title, description, actions, kicker }: { title: string; description: string; actions?: ReactNode; kicker?: { index: string; group: string } }) {
  return (
    <div className="page-header">
      <div>
        {kicker && (
          <div className="kicker">
            <span className="k-idx">{kicker.index}</span>
            <span className="k-sep">/</span>
            <span>{kicker.group}</span>
            <span className="k-sep">/</span>
            <span>VarunaSetu</span>
          </div>
        )}
        <h1>{title}</h1>
        <p>{description}</p>
      </div>
      {actions && <div className="page-actions">{actions}</div>}
    </div>
  );
}

export function Card({ title, note, actions, children, flush }: { title?: string; note?: string; actions?: ReactNode; children: ReactNode; flush?: boolean }) {
  return (
    <section className="card">
      {(title || actions) && (
        <header className="card-head">
          <div>{title && <h2>{title}</h2>}{note && <p>{note}</p>}</div>
          {actions}
        </header>
      )}
      <div className={flush ? 'card-body flush' : 'card-body'}>{children}</div>
    </section>
  );
}

/** Compact inline sparkline, drawn as a crisp SVG polyline. No dependencies. */
export function Sparkline({ data, width = 120, height = 26 }: { data: number[]; width?: number; height?: number }) {
  if (!data.length) return null;
  const max = Math.max(...data, 1);
  const min = Math.min(...data, 0);
  const span = max - min || 1;
  const step = data.length > 1 ? width / (data.length - 1) : width;
  const pts = data.map((v, i) => `${(i * step).toFixed(1)},${(height - 2 - ((v - min) / span) * (height - 4)).toFixed(1)}`);
  return (
    <svg className="spark" width={width} height={height} viewBox={`0 0 ${width} ${height}`} aria-hidden="true">
      <polygon className="spark-fill" points={`0,${height} ${pts.join(' ')} ${width},${height}`} />
      <polyline points={pts.join(' ')} />
    </svg>
  );
}

/** Metric tile. The entrance is animated in pure CSS (fade/rise), so the final number is
 *  always in the DOM immediately — no rAF count-up that can stall in background tabs. */
export function Metric({ label, value, hint, spark, delta, deltaDir, unit, accent, tick }: {
  label: string; value: number | string; hint?: string;
  spark?: number[]; delta?: string; deltaDir?: 'up' | 'down' | 'flat'; unit?: string;
  accent?: boolean; tick?: boolean;
}) {
  const display = typeof value === 'number' ? value.toLocaleString() : String(value);
  const cls = ['metric', accent ? 'accent' : '', tick ? 'tick' : ''].filter(Boolean).join(' ');
  return (
    <div className={cls}>
      <div className="label">{label}</div>
      <div className="value">{display}{unit && <span className="unit"> {unit}</span>}</div>
      {delta && <div className={`delta ${deltaDir ?? 'flat'}`}>{delta}</div>}
      {hint && <div className="hint">{hint}</div>}
      {spark && spark.length > 1 && <Sparkline data={spark} />}
    </div>
  );
}

const LABELS: Record<string, string> = { ACCEPT: 'Accepted', PROVISIONAL_ESCROW: 'Escrow', QUARANTINE: 'Quarantined', PENDING: 'Pending', CORROBORATED: 'Corroborated', EXPIRED_QUARANTINED: 'Expired' };
const TONES: Record<string, string> = { ACCEPT: 'accept', CORROBORATED: 'accept', PROVISIONAL_ESCROW: 'escrow', PENDING: 'escrow', QUARANTINE: 'quarantine', EXPIRED_QUARANTINED: 'quarantine' };

export function Badge({ state }: { state: string }) {
  return <span className={`badge ${TONES[state] ?? ''}`}>{LABELS[state] ?? state}</span>;
}

export function Banner({ tone, children }: { tone: 'error' | 'info'; children: ReactNode }) {
  return <div className={`banner ${tone}`} role={tone === 'error' ? 'alert' : 'status'}>{children}</div>;
}

export function Empty({ children }: { children: ReactNode }) {
  return <div className="empty">{children}</div>;
}

/** Scroll container so wide tables never break the page layout. */
export function TableWrap({ children }: { children: ReactNode }) {
  return <div className="table-wrap">{children}</div>;
}

export function Button({ variant = 'default', ...props }: React.ButtonHTMLAttributes<HTMLButtonElement> & { variant?: 'default' | 'primary' | 'accent' }) {
  return <button {...props} className={`btn ${variant === 'primary' ? 'primary' : variant === 'accent' ? 'accent' : ''} ${props.className ?? ''}`} />;
}

/** Link that looks like a button; opens another app (e.g. the simulator) in a new tab. */
export function LinkButton({ href, variant = 'default', children }: { href: string; variant?: 'default' | 'primary' | 'accent'; children: ReactNode }) {
  return <a className={`btn ${variant === 'primary' ? 'primary' : variant === 'accent' ? 'accent' : ''}`} href={href} target="_blank" rel="noopener noreferrer">{children}</a>;
}

/** Label/value pairs for a detail card. */
export function Facts({ items }: { items: { k: string; v: ReactNode }[] }) {
  return <dl className="facts">{items.map(({ k, v }) => <div key={k}><dt>{k}</dt><dd>{v}</dd></div>)}</dl>;
}

/** Compact horizontal stat strip — a row of labelled values with hairline dividers. */
export function StatStrip({ items }: { items: { k: string; v: ReactNode; unit?: string }[] }) {
  return (
    <div className="stat-strip">
      {items.map((it, i) => (
        <div key={it.k} style={{ animationDelay: `${i * 50}ms` }}>
          <div className="ss-label">{it.k}</div>
          <div className="ss-value">{it.v}{it.unit && <span className="unit"> {it.unit}</span>}</div>
        </div>
      ))}
    </div>
  );
}

/** Skeleton loading placeholder. */
export function Skeleton({ variant = 'row', count = 1 }: { variant?: 'row' | 'card' | 'metric'; count?: number }) {
  const cls = variant === 'card' ? 'skeleton skeleton-card' : variant === 'metric' ? 'skeleton skeleton-metric' : 'skeleton skeleton-row';
  return <>{Array.from({ length: count }, (_, i) => <div key={i} className={cls} />)}</>;
}
