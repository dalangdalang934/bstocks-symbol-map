"""Zero-dependency lookup library mapping 105 US stock & ETF tickers to Binance bStocks spot pairs & perpetuals."""

from __future__ import annotations

import json
from pathlib import Path
from typing import Any

_DATA = json.loads((Path(__file__).parent / "bstocks.json").read_text(encoding="utf-8"))
bstocks_items: list[dict[str, Any]] = _DATA["items"]
bstocks_retrieved_at: str = _DATA["retrievedAt"]

_BY_TICKER = {str(x["ticker"]).upper(): x for x in bstocks_items}
_BY_SYMBOL = {str(x["symbol"]).upper(): x for x in bstocks_items}


def lookup_stock_symbol(query: str) -> dict[str, Any] | None:
    q = str(query or "").strip().upper()
    if q.endswith("USDT"):
        q = q[:-4]
    if not q:
        return None
    if q in _BY_TICKER:
        return _BY_TICKER[q]
    if q in _BY_SYMBOL:
        return _BY_SYMBOL[q]
    lower = q.lower()
    for item in bstocks_items:
        if lower in str(item.get("name", "")).lower():
            return item
    return None


def search_stock_symbols(query: str = "") -> list[dict[str, Any]]:
    q = str(query or "").strip().lower()
    if not q:
        return list(bstocks_items)
    return [
        x
        for x in bstocks_items
        if q in str(x.get("ticker", "")).lower()
        or q in str(x.get("symbol", "")).lower()
        or q in str(x.get("perp") or "").lower()
        or q in str(x.get("name", "")).lower()
    ]


__all__ = ["bstocks_items", "bstocks_retrieved_at", "lookup_stock_symbol", "search_stock_symbols"]
