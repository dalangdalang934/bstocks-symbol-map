"""CLI for bstocks-symbol-map."""

from __future__ import annotations

import argparse
import json

from . import lookup_stock_symbol, search_stock_symbols


def main() -> int:
    parser = argparse.ArgumentParser(
        prog="bstocks-lookup",
        description="Look up US stock & ETF tickers mapped to Binance bStocks spot pairs and USDⓈ-M perpetuals.",
    )
    parser.add_argument("query", nargs="?", default="", help="Ticker, bStocks symbol, or company name (e.g. NVDA, QQQ)")
    parser.add_argument("--search", action="store_true", help="Return all partial matches instead of a single best match")
    args = parser.parse_args()

    result = search_stock_symbols(args.query) if (args.search or not args.query) else lookup_stock_symbol(args.query)
    print(json.dumps(result, indent=2, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
