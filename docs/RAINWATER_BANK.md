# Operational Rainwater Bank (`platform/bank`)

The Rainwater Bank connects building water accounts, eligible surplus discovery, demand requests, spatial allocation, and water credits:

- **Surplus Discovery (`DiscoverEligibleSurplus`)**: Never marks a building as having transferable surplus simply because its tank is full. Computes `max(0, ClosingStorage - EssentialReserve - Expected24hDemand - SafetyMargin)` and requires `AllowSurplusSharing = true` and `VerifiedFraction >= 0.7`.
- **Workflow**: Enroll participants -> register surplus/demand -> match (`POST /api/v1/bank/match`) -> manual operator approval -> confirm delivery (`POST /api/v1/bank/transfers/{id}/confirm`) -> evidence-backed credit issuance.
