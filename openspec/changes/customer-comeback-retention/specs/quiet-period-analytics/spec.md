# Spec Delta

## Purpose

Shows shop owners which weekdays and dayparts are quiet based on stamp activity so they can time retention campaigns when tables or counters are slow.

## ADDED Requirements

### Requirement: Quiet-period breakdown from stamp activity
When analytics is available for a shop scope, the analytics response SHALL include a quiet-period summary derived from stamp events (STAMP and REDEEM) over a documented recent window, broken down by weekday and daypart, identifying the quietest slots.

#### Scenario: Quiet slot identified from stamp events
- **GIVEN** a shop with stamp events concentrated on weekday mornings except Tuesday mornings which have far fewer events in the analysis window
- **WHEN** an entitled owner requests analytics including that shop
- **THEN** the quiet-period summary marks Tuesday morning among the quietest slots for that shop

#### Scenario: No stamp activity yields empty quiet summary
- **GIVEN** a shop with no stamp events in the analysis window
- **WHEN** analytics is requested for that shop
- **THEN** the quiet-period summary is empty or explicitly indicates insufficient data without failing the whole analytics response

### Requirement: Quiet-period analytics respects existing analytics entitlement
Quiet-period fields SHALL only be returned when the caller is allowed to access dashboard analytics for the requested scope. Callers without analytics entitlement MUST receive the same entitlement rejection as today's analytics endpoint.

#### Scenario: Entitled owner sees quiet periods
- **GIVEN** a shop owner with analytics entitlement
- **WHEN** they request dashboard analytics
- **THEN** the response includes quiet-period data for the scoped shops

#### Scenario: Unentitled owner blocked
- **GIVEN** a shop owner without analytics entitlement
- **WHEN** they request dashboard analytics
- **THEN** the system rejects the request with an entitlement error and does not return quiet-period data

### Requirement: Staff scope limited to authorized shops
Quiet-period analytics MUST only include shops the caller is authorized to view under the existing dashboard analytics shop-scope rules.

#### Scenario: Shop filter honored
- **GIVEN** an owner of shops A and B
- **WHEN** they request analytics with shopId=A
- **THEN** quiet-period data is only for shop A
