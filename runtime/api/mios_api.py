import json
from runtime.router import TierRouter

router = TierRouter()

def respond(text, tier="enterprise", format="json"):
    result = router.respond(text, tier)
    return (
        json.dumps(result, ensure_ascii=False, indent=2)
        if format == "json"
        else result
    )

def status(format="json"):
    result = router.status()
    return (
        json.dumps(result, ensure_ascii=False, indent=2)
        if format == "json"
        else result
    )
