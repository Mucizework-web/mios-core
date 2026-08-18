# MIOS On-Chain Program

The on-chain layer owns only deterministic settlement rules.

## Responsibilities

- authority validation
- source/destination validation
- fee validation
- fee routing
- settlement
- event emission

## Off-chain responsibilities

- AI
- orchestration
- RPC selection
- retries
- monitoring
- CFEL persistence
- UI
- analytics

## Flow

MIOS Core
  -> Payment Plan
  -> Fee Engine
  -> MIOS Program
  -> Blockchain
  -> Finalization
  -> Verification
  -> CFEL
  -> Treasury
