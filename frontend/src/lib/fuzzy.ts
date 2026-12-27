import { basename } from './paths'

export interface Match {
  path: string
  score: number
  /** Indexes into path of the matched characters. */
  hits: Set<number>
}

/**
 * Finds the characters of `query` in order within `text`, starting at `from`.
 * Consecutive characters and word starts score higher.
 */
function subsequence(text: string, query: string, from: number): Omit<Match, 'path'> | null {
  const hits = new Set<number>()
  let score = 0
  let last = -2
  let pos = from
  for (const ch of query) {
    const i = text.indexOf(ch, pos)
    if (i < 0) return null
    if (i === last + 1) score += 8
    else if (i === from || '/ -_.'.includes(text[i - 1])) score += 6
    else score -= Math.min(i - pos, 5)
    for (let k = 0; k < ch.length; k++) hits.add(i + k)
    last = i + ch.length - 1
    pos = i + ch.length
  }
  return { score, hits }
}

function matchWord(path: string, lower: string, word: string): Omit<Match, 'path'> | null {
  const nameStart = path.length - basename(path).length
  const whole = lower.lastIndexOf(word)
  if (whole >= 0) {
    const hits = new Set(Array.from({ length: word.length }, (_, k) => whole + k))
    const score = 100 + word.length * 8 + (whole >= nameStart ? 60 : 0) + (whole === nameStart ? 40 : 0)
    return { score, hits }
  }
  const inName = subsequence(lower, word, nameStart)
  if (inName) return { score: inName.score + 40, hits: inName.hits }
  return subsequence(lower, word, 0)
}

/** Best matches first. Every space-separated word of the query has to match. */
export function search(paths: string[], query: string, limit = 50): Match[] {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean)
  const found: Match[] = []
  for (const path of paths) {
    const lower = path.toLowerCase()
    // A few characters change length when lowercased, which would shift the hits.
    const text = lower.length === path.length ? lower : path
    const total: Match = { path, score: -path.length / 10, hits: new Set() }
    const all = words.every((word) => {
      const m = matchWord(path, text, word)
      if (!m) return false
      total.score += m.score
      m.hits.forEach((i) => total.hits.add(i))
      return true
    })
    if (all) found.push(total)
  }
  return found.sort((a, b) => b.score - a.score || a.path.localeCompare(b.path)).slice(0, limit)
}
