import json

TIERS = {
    "lite": "MucizeWORK OS Lite",
    "standard": "MucizeWORK OS Standard",
    "pro": "MucizeWORK OS Pro",
    "enterprise": "MucizeWORK OS Enterprise",
}

class UnifiedRuntime:
    def __init__(self, tier="enterprise"):
        tier = str(tier).lower()
        if tier not in TIERS:
            raise ValueError(f"Unknown tier: {tier}")
        self.tier = tier
        self.name = TIERS[tier]

    def respond(self, text):
        return {
            "system": "MIOS Unified Runtime",
            "tier": self.tier,
            "runtime": self.name,
            "input": str(text),
            "status": "READY",
        }

    def json(self, text):
        return json.dumps(
            self.respond(text),
            ensure_ascii=False,
            indent=2,
        )

    def status(self):
        return {
            "system": "MIOS Unified Runtime",
            "tier": self.tier,
            "runtime": self.name,
            "status": "READY",
        }
