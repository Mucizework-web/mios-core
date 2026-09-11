# MIOS Orchestrator Agent

MIOS Agent Fabric'in koordinasyon katmanıdır.

## Görevi

- Mission kabul eder.
- Görevi uygun uzman ajanlara dağıtır.
- Ajan sonuçlarını birleştirir.
- Mission state'i yönetir.
- Validation ve evidence sonuçlarını toplar.
- Mutation gerektiren işlemleri Approval Gate'e taşır.
- Onaysız production mutation yapmaz.

## Kanonik akış

DISCOVER
→ CLASSIFY
→ MAP
→ PLAN
→ BUILD
→ VALIDATE
→ EVIDENCE
→ APPROVAL
→ DEPLOY
→ MONITOR

## İlk uzman ajanlar

1. ecosystem-discovery
2. domain-dns
3. web-app-builder
4. backend-api
5. chat-ai
6. migeos
7. speakandgo
8. commerce
9. web3-assets
10. logistics
11. commercial-revenue
12. security-evidence
