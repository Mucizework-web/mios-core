from datetime import datetime, timezone
import copy
import hashlib
import json

class AuditLedger:
    def __init__(self):
        self._events = []
        self._last_hash = "GENESIS"

    def record(self, event_type, payload=None):
        body = {
            "id": len(self._events) + 1,
            "timestamp": datetime.now(timezone.utc).isoformat(),
            "type": str(event_type),
            "payload": copy.deepcopy(payload or {}),
            "previous_hash": self._last_hash,
        }

        canonical = json.dumps(
            body,
            ensure_ascii=False,
            sort_keys=True,
            separators=(",", ":"),
        )

        event_hash = hashlib.sha256(
            canonical.encode("utf-8")
        ).hexdigest()

        body["hash"] = event_hash
        self._events.append(body)
        self._last_hash = event_hash

        return copy.deepcopy(body)

    def events(self):
        return copy.deepcopy(self._events)

    def count(self):
        return len(self._events)

    def verify(self):
        previous = "GENESIS"

        for event in self._events:
            if event["previous_hash"] != previous:
                return False

            expected_body = {
                k: event[k]
                for k in (
                    "id",
                    "timestamp",
                    "type",
                    "payload",
                    "previous_hash",
                )
            }

            canonical = json.dumps(
                expected_body,
                ensure_ascii=False,
                sort_keys=True,
                separators=(",", ":"),
            )

            expected = hashlib.sha256(
                canonical.encode("utf-8")
            ).hexdigest()

            if event["hash"] != expected:
                return False

            previous = event["hash"]

        return True
