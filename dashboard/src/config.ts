export function apiBase(): string {
  const value = import.meta.env.VITE_API_BASE?.trim().replace(/\/+$/, '');
  return value || '/api';
}

export function backendUrl(path = ''): string {
  const base = apiBase();
  if (!base.startsWith('/')) return `${base}${path}`;
  const target = (import.meta.env.VITE_PROXY_TARGET?.trim() || 'http://localhost:8080').replace(/\/+$/, '');
  return `${target}${path}`;
}

export function simulatorUrl(): string {
  const value = (import.meta.env.VITE_SIM_URL?.trim() || 'http://localhost:8090').replace(/\/+$/, '');
  return `${value}/?dashboard=${encodeURIComponent(window.location.origin)}`;
}

export const dashboardUrl = (): string => import.meta.env.BASE_URL;
export const docsUrl = (): string => `${import.meta.env.BASE_URL}docs/`;
