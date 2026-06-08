// Backend APIの呼び出しを模した擬似的なネットワーク遅延。
// ローディング表示の検証ができるよう、わずかにランダム性を持たせている。
export function delay(minMs = 200, maxMs = 500) {
  const ms = minMs + Math.random() * (maxMs - minMs)
  return new Promise((resolve) => setTimeout(resolve, ms))
}
