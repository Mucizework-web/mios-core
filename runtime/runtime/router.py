from .unified_runtime import UnifiedRuntime

class TierRouter:
    ORDER = ("lite", "standard", "pro", "enterprise")

    def __init__(self):
        self.runtimes = {tier: UnifiedRuntime(tier) for tier in self.ORDER}

    def select(self, tier=None):
        tier = (tier or "enterprise").lower()
        if tier not in self.runtimes:
            raise ValueError(f"Unknown tier: {tier}")
        return self.runtimes[tier]

    def respond(self, text, tier=None):
        return self.select(tier).respond(text)

    def status(self):
        return {
            tier: runtime.status()
            for tier, runtime in self.runtimes.items()
        }
