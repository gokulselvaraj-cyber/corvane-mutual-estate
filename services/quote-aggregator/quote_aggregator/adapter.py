"""Turns a CompareCover quote request into a policy-admin quote and back.

policy-admin prices the risk (`POST /v1/quotes`, contracts/policy-admin.openapi.yaml). This adapter only maps
fields; it holds no rating logic. Motor (MTR) and Home buildings (HOM) only, as agreed for the 2027 pilot.
"""
from __future__ import annotations

import json
import os
import urllib.request
from decimal import Decimal

POLICY_ADMIN_URL = os.environ.get("POLICY_ADMIN_URL", "http://policy-admin:8080")
TIMEOUT_SECONDS = 4          # CompareCover drops a quote that takes longer than 5 s

PRODUCT_TO_LINE = {"car": "MTR", "home": "HOM"}


class UnsupportedProduct(ValueError):
    """CompareCover asked for a product the pilot does not cover."""


def to_quote_request(cc: dict) -> dict:
    """Map a CompareCover request to policy-admin's QuoteRequest."""
    line = PRODUCT_TO_LINE.get(cc.get("product", ""))
    if line is None:
        raise UnsupportedProduct(cc.get("product"))
    applicant = cc["applicant"]
    cover = cc["cover"]
    return {
        "line": line,
        "fullName": applicant["name"],
        "dateOfBirth": applicant["dob"],
        "postcode": applicant["postcode"],
        "sumInsured": float(Decimal(str(cover["sumInsured"]))),
        "voluntaryExcess": float(Decimal(str(cover.get("voluntaryExcess", 0)))),
        "priorClaims": int(cc.get("claimsLast5Years", 0)),
        "factors": {"channel": "aggregator", "aggregator": "comparecover"},
    }


def to_comparecover(quote: dict) -> dict:
    """Map policy-admin's QuoteResponse to CompareCover's result. A referred quote is returned unpriced."""
    if quote.get("referred"):
        return {"status": "DECLINED_TO_QUOTE", "reference": quote.get("quoteId")}
    return {
        "status": "QUOTED",
        "reference": quote["quoteId"],
        "annualPremium": quote["total"],
        "premiumTax": quote["ipt"],
        "excess": quote["excess"],
        "validUntil": quote["validUntil"],
    }


def quote(cc: dict) -> dict:
    """Price one CompareCover request through policy-admin."""
    body = json.dumps(to_quote_request(cc)).encode()
    req = urllib.request.Request(f"{POLICY_ADMIN_URL}/v1/quotes", data=body, method="POST",
                                 headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=TIMEOUT_SECONDS) as resp:
        return to_comparecover(json.loads(resp.read()))
