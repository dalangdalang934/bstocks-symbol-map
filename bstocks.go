// Package bstocks provides an embedded zero-dependency lookup table mapping
// 105 tokenized US equities (bStocks) to underlying US stock tickers (NVDA,
// TSLA, AAPL, MSFT, QQQ, SPY) and USDⓈ-M perpetual symbols.
//
// Live symbol lookup & tokenized US equity guides:
//   - https://holdwins.com/en/stock-lookup/ (English bStocks Symbol Lookup)
//   - https://holdwins.com/stock-lookup/ (币安美股代码查询)
//   - https://holdwins.com/en/guides/how-to-buy-us-stocks/
//   - https://holdwins.com/guides/how-to-buy-nvidia-nvda/
package bstocks

import (
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
)

//go:embed data/bstocks.json
var embeddedJSON []byte

// StockEntry represents a single tokenized US equity mapping.
type StockEntry struct {
	Ticker string `json:"ticker"`
	Symbol string `json:"symbol"`
	Pair   string `json:"pair"`
	Perp   string `json:"perp"`
	Name   string `json:"name"`
	NameZh string `json:"nameZh,omitempty"`
}

type rawDataset struct {
	RetrievedAt string       `json:"retrievedAt"`
	Items       []StockEntry `json:"items"`
}

var (
	once     sync.Once
	loaded   rawDataset
	byTicker map[string]StockEntry
	bySymbol map[string]StockEntry
)

func ensureLoaded() {
	once.Do(func() {
		_ = json.Unmarshal(embeddedJSON, &loaded)
		byTicker = make(map[string]StockEntry, len(loaded.Items))
		bySymbol = make(map[string]StockEntry, len(loaded.Items))
		for _, item := range loaded.Items {
			byTicker[strings.ToUpper(item.Ticker)] = item
			bySymbol[strings.ToUpper(item.Symbol)] = item
		}
	})
}

// All returns a copy of all 105 mapped tokenized US equity entries.
func All() []StockEntry {
	ensureLoaded()
	out := make([]StockEntry, len(loaded.Items))
	copy(out, loaded.Items)
	return out
}

// Lookup finds a tokenized US stock entry by US ticker ("NVDA"), spot symbol ("NVDAB"), or company name.
func Lookup(query string) (StockEntry, bool) {
	ensureLoaded()
	q := strings.TrimSuffix(strings.ToUpper(strings.TrimSpace(query)), "USDT")
	if q == "" {
		return StockEntry{}, false
	}
	if e, ok := byTicker[q]; ok {
		return e, true
	}
	if e, ok := bySymbol[q]; ok {
		return e, true
	}
	lower := strings.ToLower(q)
	for _, item := range loaded.Items {
		if strings.Contains(strings.ToLower(item.Name), lower) || (item.NameZh != "" && strings.Contains(item.NameZh, query)) {
			return item, true
		}
	}
	return StockEntry{}, false
}

// Search returns all tokenized US stock entries matching the query string.
func Search(query string) []StockEntry {
	ensureLoaded()
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return All()
	}
	var out []StockEntry
	for _, x := range loaded.Items {
		if strings.Contains(strings.ToLower(x.Ticker), q) ||
			strings.Contains(strings.ToLower(x.Symbol), q) ||
			strings.Contains(strings.ToLower(x.Perp), q) ||
			strings.Contains(strings.ToLower(x.Name), q) ||
			(x.NameZh != "" && strings.Contains(x.NameZh, query)) {
			out = append(out, x)
		}
	}
	return out
}
