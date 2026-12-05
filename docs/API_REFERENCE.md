# VarunaSetu API Reference

## Legacy / Core Rainwater Endpoints (Preserved)
- `POST /telemetry/readings` (Ed25519 signed envelope + durable idempotency)
- `GET /telemetry/readings`, `GET /telemetry/readings/{id}`
- `GET /escrows`, `GET /escrows/{id}`
- `GET /cells`, `GET /cells/{h3_index}/status`
- `GET /ledger/entries`, `GET /analytics/summary`, `GET /healthz`

## Building-to-City Platform Endpoints (`/api/v1`)
- **Organisations & RBAC**: `POST /api/v1/organisations`, `GET /api/v1/organisations`, `POST /api/v1/organisations/{org_id}/memberships`
- **Buildings**: `POST /api/v1/buildings`, `GET /api/v1/buildings`, `GET /api/v1/buildings/{building_id}`, `PATCH /api/v1/buildings/{building_id}`, `POST /api/v1/buildings/{building_id}/archive`
- **Sources & Meters**: `POST/GET /api/v1/buildings/{building_id}/sources`, `GET /api/v1/water-sources`, `POST/GET /api/v1/buildings/{building_id}/meters`, `POST /api/v1/water-sources/{source_id}/measurements`, `POST/GET /api/v1/buildings/{building_id}/tanker-deliveries`
- **Tanks**: `POST/GET /api/v1/buildings/{building_id}/tanks`, `POST/GET /api/v1/tanks/{tank_id}/levels`
- **Accounting**: `POST /api/v1/buildings/{building_id}/consumption`, `POST /api/v1/buildings/{building_id}/reconciliation`, `GET /api/v1/buildings/{building_id}/water-account`
- **Verification & Sensors**: `GET /api/v1/verification`, `POST/GET /api/v1/devices`, `POST /api/v1/devices/{device_id}/revoke`, `GET/POST /api/v1/devices/{device_id}/health`, `POST/GET /api/v1/maintenance`
- **Digital Twin**: `GET /api/v1/scenarios`, `POST /api/v1/simulation/{start|pause|resume|stop|step}`, `GET /api/v1/simulation/{runs|events}`, `POST/GET /api/v1/simulation/evaluations`, `GET /api/v1/simulation/ground-truth` (restricted)
- **City Intelligence & Reports**: `GET /api/v1/city/overview`, `GET /api/v1/city/water-intelligence`, `GET /api/v1/city/h3/{resolution}`, `GET /api/v1/reports/building/{building_id}?format=csv|json`
