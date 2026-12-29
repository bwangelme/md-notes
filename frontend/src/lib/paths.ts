export function dirname(path: string): string {
  return path.slice(0, Math.max(0, path.lastIndexOf('/')))
}

export function basename(path: string): string {
  return path.slice(path.lastIndexOf('/') + 1)
}

/** Relative link from the note `from` to `path`; both are relative to the notes folder. */
export function relativeLink(from: string, path: string): string {
  const up = from.split('/')
  const down = path.split('/')
  while (up.length > 1 && down.length > 1 && up[0] === down[0]) {
    up.shift()
    down.shift()
  }
  return '../'.repeat(up.length - 1) + down.join('/')
}

export function isWithin(path: string, dir: string): boolean {
  return path === dir || path.startsWith(dir + '/')
}

export function isExternal(href: string): boolean {
  return /^([a-z][a-z\d+.-]*:|\/\/)/i.test(href)
}

/** Like resolveLink, but keeps the final "/" that marks a folder. */
export function resolveNoteLink(from: string, link: string): string | null {
  const path = resolveLink(from, link)
  return path && /\/$/.test(link.split(/[?#]/)[0]) ? path + '/' : path
}

/** Resolves a link found in the note `from`; null if it leaves the notes folder. */
export function resolveLink(from: string, link: string): string | null {
  let target = link.split(/[?#]/)[0]
  try {
    target = decodeURIComponent(target)
  } catch {
    // A stray % is part of the name.
  }
  const parts = target.startsWith('/') ? [] : dirname(from).split('/').filter(Boolean)
  for (const part of target.split('/')) {
    if (part === '' || part === '.') continue
    if (part !== '..') parts.push(part)
    else if (parts.pop() === undefined) return null
  }
  return parts.join('/')
}
