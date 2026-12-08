import { render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import App from './App';

describe('platform routes', () => {
  beforeEach(() => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ items: [], registered_buildings: 0, reporting_buildings: 0, data_completeness: 0, total_inflow_litres: 0, aggregate_storage_litres: 0, coverage_limitation: 'No registered buildings', cells: [] }),
    }));
  });

  it('renders Building Management screen', async () => {
    window.location.hash = '#/buildings';
    render(<App />);
    expect(await screen.findByRole('heading', { name: 'Building management' })).toBeInTheDocument();
  });

  it('renders Digital Twin screen', async () => {
    window.location.hash = '#/twin';
    render(<App />);
    expect(await screen.findByRole('heading', { name: 'Urban water digital twin' })).toBeInTheDocument();
  });

  it('renders Rainwater Bank, Allocation, and Credit Explorer screens', async () => {
    window.location.hash = '#/bank';
    const { rerender } = render(<App />);
    expect(await screen.findByRole('heading', { name: 'Operational Rainwater Bank' })).toBeInTheDocument();

    window.location.hash = '#/allocation';
    rerender(<App />);
    expect(await screen.findByRole('heading', { name: 'Spatial-graph allocation' })).toBeInTheDocument();

    window.location.hash = '#/credits';
    rerender(<App />);
    expect(await screen.findByRole('heading', { name: 'Verifiable water credit ledger' })).toBeInTheDocument();

    window.location.hash = '#/water-intel';
    rerender(<App />);
    expect(await screen.findByRole('heading', { name: 'Water intelligence & Sankey' })).toBeInTheDocument();

    window.location.hash = '#/ml-intel';
    rerender(<App />);
    expect(await screen.findByRole('heading', { name: 'ML intelligence & forecasting' })).toBeInTheDocument();

    window.location.hash = '#/geo-analytics';
    rerender(<App />);
    expect(await screen.findByRole('heading', { name: 'Geospatial analytics' })).toBeInTheDocument();
  });
});
