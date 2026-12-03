import { readFileSync } from 'node:fs';

const dataset = JSON.parse(readFileSync(new URL('../data/bstocks.json', import.meta.url), 'utf8'));

export const bstocksItems = dataset.items;
export const bstocksRetrievedAt = dataset.retrievedAt;

const byTicker = new Map(dataset.items.map((x) => [x.ticker.toUpperCase(), x]));
const bySymbol = new Map(dataset.items.map((x) => [x.symbol.toUpperCase(), x]));

/** Look up an entry by US stock ticker (`NVDA`), bStocks spot symbol (`NVDAB`), or company name. */
export function lookupStockSymbol(query) {
  const q = String(query ?? '').trim().toUpperCase().replace(/USDT$/, '');
  if (!q) return null;
  if (byTicker.has(q)) return byTicker.get(q);
  if (bySymbol.has(q)) return bySymbol.get(q);
  const lower = q.toLowerCase();
  return dataset.items.find((x) => x.name.toLowerCase().includes(lower)) || null;
}

/** Search all matching tokenized US stock entries. */
export function searchStockSymbols(query = '') {
  const q = String(query ?? '').trim().toLowerCase();
  if (!q) return [...dataset.items];
  return dataset.items.filter(
    (x) =>
      x.ticker.toLowerCase().includes(q) ||
      x.symbol.toLowerCase().includes(q) ||
      (x.perp && x.perp.toLowerCase().includes(q)) ||
      x.name.toLowerCase().includes(q)
  );
}
