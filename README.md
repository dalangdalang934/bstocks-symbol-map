# bstocks-symbol-map

Zero-dependency **Python** & **JavaScript (ESM)** dataset + CLI mapping **105 tokenized US equities (`bStocks`)** to their underlying US stock/ETF tickers (`NVDA`, `TSLA`, `AAPL`, `MSFT`, `GOOGL`, `AMZN`, `QQQ`, `SPY`, `SPCX`, `CRWV`, etc.), spot pair symbols (`<TICKER>B`), first trading dates, and matching USDT-margined perpetual contract symbols (`<TICKER>USDT`).

- **Interactive Web Lookup (6 Languages)**: [Tokenized US Stock Symbol Lookup (`holdwins.com/en/stock-lookup/`)](https://holdwins.com/en/stock-lookup/) · [美股代币代码查询 (`holdwins.com/stock-lookup/`)](https://holdwins.com/stock-lookup/)
- **Full Reference Table & Product Structure**: [bStocks Pairs, Issuer Structure & Investor Rights](https://holdwins.com/en/guides/binance-tokenized-stocks-safety/) · [中文版完整代码表](https://holdwins.com/guides/binance-tokenized-stocks-safety/)

---

## Python Installation & Quick Start

```bash
pip install bstocks-symbol-map
bstocks-lookup NVDA
```

```python
from bstocks_symbol_map import lookup_stock_symbol

print(lookup_stock_symbol("NVDA"))
```

---

## Naming Convention: US Ticker vs `bStocks` vs Perpetuals

| Instrument | Example (NVIDIA) | Market Type | Key Characteristics |
| --- | --- | --- | --- |
| **US Equity / ETF** | `NVDA` / `QQQ` | Regulated Securities Broker | Direct share ownership, voting rights, dividend distribution |
| **bStocks Spot** | `NVDAB` / `QQQB` | Tokenized Security Spot | Tracks underlying price (`Ticker + B`); distinct issuer terms & regional eligibility |
| **USDT Perpetual** | `NVDAUSDT` | Crypto Derivatives | Margin/leverage, periodic funding fees, no share ownership |

## Quick Start

```js
import { lookupStockSymbol, searchStockSymbols } from './src/index.mjs';

console.log(lookupStockSymbol('NVDA'));
// { ticker: 'NVDA', symbol: 'NVDAB', name: 'NVIDIA', firstTrade: '2026-06-11', perp: 'NVDAUSDT', perpListed: '2026-03-26' }

console.log(searchStockSymbols('etf').length);
```

## Related Guides & Tools

- [Interactive Stock Symbol Lookup (EN)](https://holdwins.com/en/stock-lookup/) · [币安美股代码查询](https://holdwins.com/stock-lookup/)
- [How to Buy US Stocks & ETFs Guide (EN)](https://holdwins.com/en/guides/how-to-buy-us-stocks/) · [中国散户怎么买美股](https://holdwins.com/guides/how-to-buy-us-stocks/)
- [NVIDIA (`NVDA` / `NVDAB` / `NVDAUSDT`)](https://holdwins.com/guides/how-to-buy-nvidia-nvda/) · [Nasdaq-100 (`QQQ` / `QQQB`)](https://holdwins.com/guides/how-to-buy-nasdaq-qqq/) · [S&P 500 (`SPY` / `SPYB`)](https://holdwins.com/guides/how-to-buy-sp500-spy/)
- [HIP-3 On-Chain Stock Perps vs Tokenized Stocks](https://holdwins.com/en/guides/rwa-tokenized-stocks-contracts/)

## License

MIT © [HoldWins](https://holdwins.com)

---

## Go Module Installation (`pkg.go.dev`)

```bash
go get github.com/dalangdalang934/bstocks-symbol-map@latest
```

```go
import "bstocks" // github.com/dalangdalang934/bstocks-symbol-map

nvda, ok := bstocks.Lookup("NVDA")
```

- **Go Module (`pkg.go.dev`)**: [https://pkg.go.dev/github.com/dalangdalang934/bstocks-symbol-map](https://pkg.go.dev/github.com/dalangdalang934/bstocks-symbol-map)
- **Ticker Deep Dives**: [How to Buy Tokenized US Stocks (EN)](https://holdwins.com/en/guides/how-to-buy-us-stocks/) · [NVIDIA (NVDA)](https://holdwins.com/guides/how-to-buy-nvidia-nvda/) · [Nasdaq-100 (QQQ)](https://holdwins.com/guides/how-to-buy-nasdaq-qqq/) · [Tesla (TSLA)](https://holdwins.com/en/guides/how-to-buy-tesla-tsla/) · [Apple (AAPL)](https://holdwins.com/en/guides/how-to-buy-apple-aapl/)
