"""Claim velocity: the same policyholder claiming again soon after an earlier claim.

Applies to every product line. claims-service passes the gap as `attributes["days_since_last_claim"]`
(from claims.claim, any of the holder's policies). Added after the 2026 Q3 counter-fraud review (FRD-212).
"""
from ..models import Indicator, ScoreRequest

VELOCITY_WINDOW_DAYS = 60
VELOCITY_WEIGHT = 0.20


def evaluate(req: ScoreRequest) -> list[Indicator]:
    gap = (req.attributes or {}).get("days_since_last_claim")
    if isinstance(gap, (int, float)) and 0 <= gap < VELOCITY_WINDOW_DAYS:
        return [Indicator(code="CLAIM_VELOCITY", weight=VELOCITY_WEIGHT,
                          detail=f"another claim {int(gap)} days earlier")]
    return []
